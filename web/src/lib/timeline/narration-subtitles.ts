// 旁白文稿 → 字幕时间轴估算。
//
// 语音供应商的音频合同不返回句子或词级时间戳，因此这里按“句子字数 + 句末停顿权重”
// 把旁白音频时长分配给各句，生成可继续编辑的字幕片段。它是估算，不是强制对齐；
// 用户在时间线或字幕弹窗里可以逐条调整起止时间。

import type { SrtEntry } from "@/types/timeline";

export const NARRATION_MAX_CHARS_PER_ENTRY = 30;
export const NARRATION_MIN_ENTRY_MS = 600;

const SENTENCE_END_CHARS = "。！？!?；;";
const CLAUSE_END_CHARS = "，,、：:";

export type NarrationSubtitleOptions = {
    /** 单条字幕最大字符数，超过后按逗号/顿号或长度切分。默认 30 */
    maxCharsPerEntry?: number;
};

function visibleLength(text: string): number {
    return Array.from(text.replace(/\s+/g, "")).length;
}

/** 在句号/问号/感叹号/分号或换行处切句，保留标点。 */
function splitSentences(text: string): string[] {
    const sentences: string[] = [];
    for (const line of text.replace(/\r\n?/g, "\n").split("\n")) {
        const trimmed = line.trim();
        if (!trimmed) continue;
        let start = 0;
        for (let index = 0; index < trimmed.length; index += 1) {
            if (!SENTENCE_END_CHARS.includes(trimmed[index])) continue;
            const piece = trimmed.slice(start, index + 1).trim();
            if (piece) sentences.push(piece);
            start = index + 1;
        }
        const tail = trimmed.slice(start).trim();
        if (tail) sentences.push(tail);
    }
    return sentences;
}

/** 长句优先在逗号/顿号/冒号处切成短语；单个短语仍超长时按字符硬切。 */
function splitLongSentence(sentence: string, maxChars: number): string[] {
    const clauses = sentence.match(/[^，,、：:]*[，,、：:]?/g)?.map((part) => part.trim()).filter(Boolean) ?? [];
    const pieces: string[] = [];
    let current = "";
    const flush = () => {
        if (current) pieces.push(current);
        current = "";
    };
    for (const clause of clauses.length ? clauses : [sentence]) {
        if (visibleLength(clause) > maxChars) {
            flush();
            let chunk = "";
            for (const char of Array.from(clause)) {
                chunk += char;
                if (visibleLength(chunk) >= maxChars) {
                    pieces.push(chunk);
                    chunk = "";
                }
            }
            if (chunk) pieces.push(chunk);
            continue;
        }
        if (!current) {
            current = clause;
        } else if (visibleLength(current) + visibleLength(clause) <= maxChars) {
            current += clause;
        } else {
            flush();
            current = clause;
        }
    }
    flush();
    return pieces;
}

/** 切分旁白文稿为字幕条目文本（不含时间）。空文本或只有空白/标点时返回空数组。 */
export function splitNarrationSentences(text: string, maxCharsPerEntry = NARRATION_MAX_CHARS_PER_ENTRY): string[] {
    const maxChars = Math.max(6, Math.round(maxCharsPerEntry));
    const entries: string[] = [];
    for (const sentence of splitSentences(text)) {
        if (visibleLength(sentence) === 0) continue;
        if (visibleLength(sentence) <= maxChars) {
            entries.push(sentence);
        } else {
            entries.push(...splitLongSentence(sentence, maxChars));
        }
    }
    // 纯标点（如 "……"、"！！"）不是可朗读内容，不生成空字幕。
    return entries.filter((entry) => /[\p{L}\p{N}]/u.test(entry));
}

/** 权重 = 字数 + 句末停顿；句号类停顿比逗号类更长。 */
function narrationEntryWeight(text: string): number {
    const body = text.replace(/\s+/g, "");
    const tail = body.slice(-1);
    const pause = SENTENCE_END_CHARS.includes(tail) ? 3 : CLAUSE_END_CHARS.includes(tail) ? 1 : 0;
    return Math.max(1, visibleLength(body)) + pause;
}

/** 按权重分配时长且不短于 minMs；总时长太短时退化为按权重比例。 */
function allocateDurations(weights: number[], totalMs: number, minMs: number): number[] {
    const count = weights.length;
    const sum = weights.reduce((total, weight) => total + weight, 0) || count;
    if (totalMs >= count * minMs) {
        const extra = totalMs - count * minMs;
        return weights.map((weight) => minMs + (extra * weight) / sum);
    }
    return weights.map((weight) => (totalMs * weight) / sum);
}

/**
 * 按旁白时长估算字幕时间轴（节点本地时间，从 0 开始）。
 * 最后一条结束于 durationMs，条目之间首尾相接。
 */
export function estimateNarrationSubtitleEntries(text: string, durationMs: number, options: NarrationSubtitleOptions = {}): SrtEntry[] {
    const totalMs = Math.max(0, Math.round(durationMs));
    const sentences = splitNarrationSentences(text, options.maxCharsPerEntry);
    if (!sentences.length || totalMs < sentences.length) return [];
    const durations = allocateDurations(
        sentences.map(narrationEntryWeight),
        totalMs,
        Math.min(NARRATION_MIN_ENTRY_MS, Math.floor(totalMs / sentences.length)),
    );
    let cursor = 0;
    return sentences.map((sentence, index) => {
        const startMs = Math.round(cursor);
        cursor += durations[index];
        const endMs = index === sentences.length - 1 ? totalMs : Math.max(startMs + 1, Math.round(cursor));
        return { index: index + 1, startMs, endMs, text: sentence };
    });
}