const MAX_BYTES = 2 * 1024 * 1024;

export async function readCsvFile(file: File): Promise<string> {
  if (file.size > MAX_BYTES) throw new Error('The file is larger than 2 MB.');
  const bytes = new Uint8Array(await file.arrayBuffer());
  if (bytes[0] === 0xff && bytes[1] === 0xfe) return decode('utf-16le', bytes);
  if (bytes[0] === 0xfe && bytes[1] === 0xff) return decode('utf-16be', bytes);
  try {
    return decode('utf-8', bytes);
  } catch {
    return decode('windows-1252', bytes);
  }
}

function decode(encoding: string, bytes: Uint8Array) {
  return new TextDecoder(encoding, { fatal: true }).decode(bytes);
}
