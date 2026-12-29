import { afterEach, describe, expect, it, vi } from 'vitest';
import { downloadBlob } from './download';

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe('downloadBlob', () => {
  it('downloads under the file name and releases the object URL', () => {
    const create = vi.fn(() => 'blob:csv');
    const revoke = vi.fn();
    vi.stubGlobal(
      'URL',
      Object.assign(class extends URL {}, {
        createObjectURL: create,
        revokeObjectURL: revoke,
      }),
    );
    const clicked: [string, string][] = [];
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
      this: HTMLAnchorElement,
    ) {
      clicked.push([this.href, this.download]);
    });
    const blob = new Blob(['a;b']);

    downloadBlob(blob, 'transactions.csv');

    expect(create).toHaveBeenCalledWith(blob);
    expect(clicked).toEqual([['blob:csv', 'transactions.csv']]);
    expect(revoke).toHaveBeenCalledWith('blob:csv');
    expect(document.querySelector('a')).toBeNull();
  });
});
