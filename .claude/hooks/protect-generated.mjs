import { readInput } from './read-input.mjs';

const input = await readInput();
const file = (input.tool_input?.file_path ?? '').replaceAll(
  String.fromCharCode(92),
  '/',
);
const protectedPaths = [
  'server/internal/gen/',
  'server/internal/store/db/',
  'packages/api-client/src/generated/',
];
if (protectedPaths.some((p) => file.includes(p))) {
  console.error('Generated code: edit openapi.yaml or the SQL, then run /gen');
  process.exit(2);
}
