/** A tag whose hole starts a waveform. Same drawing as the app icon. */
export function Logo({size}: {size: number}) {
  return (
    <svg width={size} height={size} viewBox="0 0 64 64" aria-hidden>
      <path fill="var(--accent)" d="M22.6 10H52a8 8 0 0 1 8 8v28a8 8 0 0 1-8 8H22.6a8 8 0 0 1-6.1-2.8L5.3 37.9a9 9 0 0 1 0-11.8l11.2-13.3a8 8 0 0 1 6.1-2.8Z" />
      <circle cx="16.5" cy="32" r="3.6" fill="#131211" />
      <g stroke="#131211" strokeWidth="5" strokeLinecap="round"><path d="M27.5 28.5v7M36 21.5v21M44.5 25.5v13M52.5 29.5v5" /></g>
    </svg>
  );
}
