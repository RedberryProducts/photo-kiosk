const HEADER_END = new Uint8Array([13, 10, 13, 10]);
const CONTENT_LENGTH = /content-length:\s*(\d+)/i;

export async function readMjpeg(body: ReadableStream<Uint8Array>, onFrame: (jpeg: Uint8Array) => void) {
    const reader = body.getReader();
    const decoder = new TextDecoder();
    let buffer = new Uint8Array(0);

    for (;;) {
        const { done, value } = await reader.read();
        if (done) return;
        buffer = concat(buffer, value);

        for (;;) {
            const head = indexOf(buffer, HEADER_END);
            if (head < 0) break;
            const start = head + HEADER_END.length;
            const length = Number(CONTENT_LENGTH.exec(decoder.decode(buffer.subarray(0, head)))?.[1] ?? 0);
            if (!length) {
                buffer = buffer.slice(start);
                continue;
            }
            if (buffer.length < start + length) break;
            onFrame(buffer.slice(start, start + length));
            buffer = buffer.slice(start + length);
        }
    }
}

function concat(a: Uint8Array, b: Uint8Array) {
    const joined = new Uint8Array(a.length + b.length);
    joined.set(a);
    joined.set(b, a.length);
    return joined;
}

function indexOf(haystack: Uint8Array, needle: Uint8Array) {
    outer: for (let i = 0; i <= haystack.length - needle.length; i++) {
        for (let j = 0; j < needle.length; j++) if (haystack[i + j] !== needle[j]) continue outer;
        return i;
    }
    return -1;
}
