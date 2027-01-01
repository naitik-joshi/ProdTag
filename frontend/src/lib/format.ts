// Wails rejects with plain strings; Go error strings start in lower case.
export function errorText(error: unknown): string {
  const text = error instanceof Error ? error.message : String(error || 'Something went wrong');
  return text.charAt(0).toUpperCase() + text.slice(1);
}

export function plural(count: number, one: string, many = `${one}s`): string {
  return `${count} ${count === 1 ? one : many}`;
}

export function duration(ms?: number | null): string {
  if (!ms || ms < 50) return ''; // too short to mean anything
  if (ms < 10_000) return `${(ms / 1000).toFixed(1)} s`;
  const seconds = Math.round(ms / 1000);
  if (seconds < 60) return `${seconds} s`;
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
}

// A clock time never goes stale on screen, unlike "3 minutes ago".
export function clock(timestamp: string): string {
  const date = new Date(timestamp);
  const time = date.toLocaleTimeString([], {hour: '2-digit', minute: '2-digit'});
  if (date.toDateString() === new Date().toDateString()) return time;
  return `${date.toLocaleDateString([], {day: 'numeric', month: 'short'})}, ${time}`;
}

export function cx(...names: (string | false | null | undefined)[]): string {
  return names.filter(Boolean).join(' ');
}

/** Shortens a path in the home folder to ~/…, as a shell would show it. */
export function tilde(path: string, home: string): string {
  return home && path.startsWith(home) ? `~${path.slice(home.length)}` : path;
}
