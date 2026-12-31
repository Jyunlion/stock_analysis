import { createReadStream, existsSync, readFileSync, readdirSync, statSync } from 'node:fs';
import { homedir } from 'node:os';
import { basename, join } from 'node:path';
import { createInterface } from 'node:readline';

const CLAUDE_PROJECTS = join(process.env.CLAUDE_CONFIG_DIR || join(homedir(), '.claude'), 'projects');
const CODEX_ROOT = process.env.CODEX_HOME || join(homedir(), '.codex');
const IMAGE_CHARS = 6000;
const BACKGROUND_ORIGINS = new Set(['task-notification', 'peer', 'coordinator']);
const DENIED = /^(The user doesn't want to|Permission (for|to) .* denied|.*requires approval)/i;

export const logFolders = [CLAUDE_PROJECTS, join(CODEX_ROOT, 'sessions'), join(CODEX_ROOT, 'archived_sessions')];

const listJsonl = (folder) => {
  if (!existsSync(folder)) return [];
  return readdirSync(folder, { withFileTypes: true }).flatMap((entry) => {
    const path = join(folder, entry.name);
    if (entry.isDirectory()) return listJsonl(path);
    return entry.name.endsWith('.jsonl') ? [path] : [];
  });
};

const isSubagentFile = (path) => /[\\/]subagents[\\/]/.test(path);

const parseJson = (text, fallback) => {
  try { return JSON.parse(text); } catch { return fallback; }
};

const readJsonFile = (path) => (existsSync(path) ? parseJson(readFileSync(path, 'utf8'), {}) : {});

async function* records(path) {
  const lines = createInterface({ input: createReadStream(path, 'utf8'), crlfDelay: Infinity });
  for await (const line of lines) {
    const record = line ? parseJson(line, null) : null;
    if (record && typeof record === 'object') yield record;
  }
}

const sizeOf = (content) => {
  if (typeof content === 'string') return content.length;
  if (!Array.isArray(content)) return content ? JSON.stringify(content).length : 0;
  return content.reduce((sum, part) => {
    if (part?.type === 'image' || part?.type === 'input_image') return sum + IMAGE_CHARS;
    return sum + (typeof part?.text === 'string' ? part.text.length : JSON.stringify(part ?? '').length);
  }, 0);
};

const textOf = (content) => {
  if (typeof content === 'string') return content;
  if (!Array.isArray(content)) return '';
  return content.map((part) => part?.text ?? '').join('\n');
};

const claudeUsage = (usage = {}) => {
  const written = usage.cache_creation_input_tokens ?? 0;
  const longWrite = usage.cache_creation?.ephemeral_1h_input_tokens ?? 0;
  return {
    input: usage.input_tokens ?? 0,
    writeShort: Math.max(0, written - longWrite),
    writeLong: longWrite,
    read: usage.cache_read_input_tokens ?? 0,
    output: usage.output_tokens ?? 0,
  };
};

const claudeEvents = (record) => {
  const place = { time: Date.parse(record.timestamp), folder: record.cwd, branch: record.gitBranch };
  if (record.type === 'system' && record.subtype === 'compact_boundary') return [{ ...place, kind: 'compaction' }];
  if (record.attachment?.type === 'invoked_skills') return [{ ...place, kind: 'restored', chars: sizeOf((record.attachment.skills ?? []).map((skill) => ({ text: skill.content ?? '' }))) }];
  const content = record.message?.content;
  if (record.type === 'assistant' && record.message) {
    const id = record.message.id ?? record.uuid;
    const calls = (Array.isArray(content) ? content : []).filter((part) => part?.type === 'tool_use');
    return [
      { ...place, kind: 'request', id, model: record.message.model, usage: claudeUsage(record.message.usage) },
      ...calls.map((part) => ({ ...place, kind: 'call', id: part.id, request: id, name: part.name, input: part.input ?? {} })),
    ];
  }
  if (record.type !== 'user') return [];
  const results = (Array.isArray(content) ? content : []).filter((part) => part?.type === 'tool_result');
  if (results.length) {
    return results.map((part) => ({
      ...place,
      kind: 'result',
      id: part.tool_use_id,
      chars: sizeOf(part.content),
      failed: part.is_error === true,
      denied: part.is_error === true && DENIED.test(textOf(part.content)),
    }));
  }
  if (BACKGROUND_ORIGINS.has(record.origin?.kind)) return [{ ...place, kind: 'notice' }];
  if (record.sourceToolUseID) return [{ ...place, kind: 'extra', id: record.sourceToolUseID, chars: sizeOf(content) }];
  if (record.isMeta || record.isCompactSummary) return [];
  const invoked = textOf(content).match(/<command-name>\/?([\w:-]+)<\/command-name>/)?.[1];
  return [{ ...place, kind: 'prompt', invoked }];
};

async function readClaude(path) {
  const events = [];
  let recordedCost = 0;
  for await (const record of records(path)) {
    events.push(...claudeEvents(record));
    if (record.type === 'cost-state') recordedCost = Math.max(recordedCost, record.totalCostUSD ?? 0);
  }
  const meta = isSubagentFile(path) ? readJsonFile(path.replace(/\.jsonl$/, '.meta.json')) : {};
  return {
    tool: 'claude',
    id: basename(path, '.jsonl'),
    isSubagent: isSubagentFile(path),
    parentCall: meta.toolUseId,
    task: meta.description,
    role: meta.agentType,
    recordedCost,
    events,
  };
}

const codexUsage = (total, previous) => {
  const grown = (key) => Math.max(0, (total[key] ?? 0) - (previous[key] ?? 0));
  const read = grown('cached_input_tokens');
  const written = grown('cache_write_input_tokens');
  return { input: Math.max(0, grown('input_tokens') - read - written), writeShort: written, writeLong: 0, read, output: grown('output_tokens') };
};

const codexFailed = (output) => {
  const parsed = typeof output === 'string' ? parseJson(output, null) : output;
  const [status] = textOf(output?.content ?? output).split(/^(?:Total output lines|Output):/m);
  const exitCode = parsed?.metadata?.exit_code ?? parsed?.exit_code ?? status.match(/(?:exited with code|^Exit code:) (-?\d+)/m)?.[1];
  return exitCode !== undefined && Number(exitCode) !== 0;
};

const isCodexPrompt = (payload) => payload.type === 'user_message' || (payload.type === 'item_completed' && payload.item?.type === 'UserMessage');

const codexCall = (payload) => {
  if (payload.type === 'local_shell_call') return { name: 'shell', input: { command: payload.action?.command } };
  return { name: payload.name, input: parseJson(payload.arguments ?? '', { text: payload.input ?? payload.arguments ?? '' }) };
};

async function readCodex(path) {
  const events = [];
  let sessionId;
  let isSubagent = false;
  let folder;
  let branch;
  let model;
  let total;
  let requestNumber = 0;
  for await (const record of records(path)) {
    const payload = record.payload ?? {};
    const place = { time: Date.parse(record.timestamp), folder, branch };
    if (record.type === 'session_meta' && !sessionId) {
      sessionId = payload.id;
      isSubagent = Boolean(payload.source?.subagent ?? payload.source?.internal);
      folder = payload.cwd;
      branch = payload.git?.branch;
    } else if (record.type === 'turn_context') {
      folder = payload.cwd ?? folder;
      model = payload.model ?? model;
    } else if (record.type === 'compacted') {
      events.push({ ...place, kind: 'compaction' });
    } else if (record.type === 'event_msg' && isCodexPrompt(payload)) {
      events.push({ ...place, kind: 'prompt' });
    } else if (record.type === 'event_msg' && payload.type === 'token_count' && payload.info?.total_token_usage) {
      const next = payload.info.total_token_usage;
      const usage = total ? codexUsage(next, total) : codexUsage(payload.info.last_token_usage ?? next, {});
      if (usage.input + usage.writeShort + usage.read + usage.output > 0) {
        events.push({ ...place, kind: 'request', id: `codex:${JSON.stringify(next)}`, model, usage });
        requestNumber += 1;
      }
      total = next;
    } else if (record.type === 'response_item' && /^(function|custom_tool|local_shell)_call$/.test(payload.type)) {
      events.push({ ...place, kind: 'call', id: payload.call_id, request: requestNumber, ...codexCall(payload) });
    } else if (record.type === 'response_item' && /^(function|custom_tool)_call_output$/.test(payload.type)) {
      const failed = codexFailed(payload.output);
      events.push({ ...place, kind: 'result', id: payload.call_id, chars: sizeOf(payload.output), failed, denied: false });
    } else if (record.type === 'response_item' && payload.type === 'message' && payload.role === 'user') {
      const skill = textOf(payload.content).match(/^\s*<skill>\s*<name>([\w:.-]+)<\/name>/)?.[1];
      if (skill) events.push({ ...place, kind: 'skill', invoked: skill });
    }
  }
  return { tool: 'codex', id: sessionId ?? basename(path, '.jsonl'), isSubagent, events };
}

export async function* transcripts(since) {
  const recent = (path) => statSync(path).mtimeMs >= since;
  const claude = listJsonl(CLAUDE_PROJECTS).filter(recent).sort((a, b) => isSubagentFile(a) - isSubagentFile(b));
  for (const path of claude) yield readClaude(path);
  const codex = logFolders.slice(1).flatMap(listJsonl).filter(recent).sort((a, b) => (basename(a) < basename(b) ? -1 : 1));
  for (const path of codex) yield readCodex(path);
}
