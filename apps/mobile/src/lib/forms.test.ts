import { z } from 'zod';
import { parseForm } from './forms';

const schema = z
  .object({ name: z.string().min(1, 'Required'), n: z.string() })
  .transform((v) => ({ ...v, upper: v.name.toUpperCase() }));

describe('parseForm', () => {
  it('returns the transformed data when valid', () => {
    expect(parseForm(schema, { name: 'a', n: '1' })).toEqual({
      data: { name: 'a', n: '1', upper: 'A' },
    });
  });

  it('maps issues to their first field message', () => {
    expect(parseForm(schema, { name: '', n: 1 }).errors).toMatchObject({
      name: 'Required',
    });
    expect(
      Object.keys(parseForm(schema, { name: '', n: 1 }).errors ?? {}),
    ).toEqual(['name', 'n']);
  });
});
