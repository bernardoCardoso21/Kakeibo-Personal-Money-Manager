// Turns the recorded tour into docs/screenshots/tour.gif. ffmpeg runs in a container, so it needn't be installed.
import { execFileSync } from 'node:child_process';
import { statSync } from 'node:fs';
import path from 'node:path';

const MAX_BYTES = 10 * 1024 * 1024;
const web = path.resolve(import.meta.dirname, '..');
const video = path.join(web, 'test-results/tour-video');
const out = path.resolve(web, '../../docs/screenshots');

execFileSync(
  'docker',
  [
    'run',
    '--rm',
    '-v',
    `${video}:/in:ro`,
    '-v',
    `${out}:/out`,
    'jrottenberg/ffmpeg:7.1-alpine',
    '-y',
    '-v',
    'error',
    '-i',
    '/in/tour.webm',
    '-filter_complex',
    'fps=10,scale=960:-1:flags=lanczos,split[a][b];[a]palettegen=stats_mode=diff[p];[b][p]paletteuse=dither=none:diff_mode=rectangle',
    '/out/tour.gif',
  ],
  { stdio: 'inherit' },
);

const { size } = statSync(path.join(out, 'tour.gif'));
console.log(`tour.gif: ${(size / 1024 / 1024).toFixed(1)} MB`);
if (size > MAX_BYTES) {
  console.error(
    'tour.gif is over 10 MB; shorten the tour or lower the frame rate',
  );
  process.exit(1);
}
