import type { Result } from './model';

export function explain(result: Result, err?: string): string {
  const lines: string[] = [];
  if (result.message) {
    lines.push(result.message);
  }
  if (err) {
    if (err.includes('permission denied')) {
      lines.push('Permission denied. Grant storage write access, then try again.');
    } else {
      lines.push(err);
    }
  }
  if (result.targetUnusable) {
    lines.push('The target may be unusable and must be flashed again before use.');
  }
  return lines.join(' ');
}
