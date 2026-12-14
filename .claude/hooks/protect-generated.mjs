import { readInput } from './read-input.mjs';
import { repoRelative } from './paths.mjs';

const protectedDirs = [
  'server/internal/gen/',
  'server/internal/store/db/',
  'packages/api-client/src/generated/',
];

try {
  const input = await readInput();
  const rel = repoRelative(input.tool_input?.file_path ?? '');
  if (protectedDirs.some((dir) => rel.startsWith(dir))) {
    console.error(
      'Generated code: edit openapi.yaml or the SQL, then run /gen',
    );
    process.exit(2);
  }
} catch (err) {
  // Exit 2 so a broken guard blocks the edit instead of letting it through.
  console.error(`protect-generated hook failed: ${err.message}`);
  process.exit(2);
}
