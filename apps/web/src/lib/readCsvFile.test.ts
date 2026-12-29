import { describe, expect, it } from 'vitest';
import { readCsvFile } from './readCsvFile';

const MAX = 2 * 1024 * 1024;
const file = (bytes: number[] | Uint8Array<ArrayBuffer>) =>
  new File([new Uint8Array(bytes)], 'bank.csv');
const latin = (text: string) => [...text].map((c) => c.charCodeAt(0));

describe('readCsvFile', () => {
  it('reads UTF-8', async () => {
    const bytes = new TextEncoder().encode('Preço;Almoço');
    await expect(readCsvFile(file(bytes))).resolves.toBe('Preço;Almoço');
  });

  it('drops a UTF-8 byte order mark', async () => {
    await expect(
      readCsvFile(file([0xef, 0xbb, 0xbf, ...latin('a;b')])),
    ).resolves.toBe('a;b');
  });

  it('falls back to Windows-1252', async () => {
    const bytes = [...latin('Descrição '), 0x80];
    await expect(readCsvFile(file(bytes))).resolves.toBe('Descrição €');
  });

  it.each([
    ['little endian', [0xff, 0xfe, 0x61, 0x00, 0xe7, 0x00]],
    ['big endian', [0xfe, 0xff, 0x00, 0x61, 0x00, 0xe7]],
  ])('reads UTF-16 %s by its byte order mark', async (_, bytes) => {
    await expect(readCsvFile(file(bytes))).resolves.toBe('aç');
  });

  it('explains that an invalid UTF-16 file is not text', async () => {
    await expect(readCsvFile(file([0xff, 0xfe, 0x61]))).rejects.toThrow(
      'The file could not be read as text.',
    );
  });

  it('accepts a file of exactly 2 MiB', async () => {
    const text = await readCsvFile(file(new Uint8Array(MAX).fill(0x61)));
    expect(text).toHaveLength(MAX);
  });

  it('rejects a file over 2 MiB', async () => {
    await expect(readCsvFile(file(new Uint8Array(MAX + 1)))).rejects.toThrow(
      'The file is larger than 2 MB.',
    );
  });
});
