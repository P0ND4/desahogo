export function Logo({size = 28}: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 64 64" aria-hidden>
      <defs>
        <linearGradient id="logo-g" gradientUnits="userSpaceOnUse" x1="14" y1="12" x2="50" y2="48">
          <stop offset="0" stopColor="#4285F4"/>
          <stop offset="0.55" stopColor="#9B72CB"/>
          <stop offset="1" stopColor="#D96570"/>
        </linearGradient>
      </defs>
      <rect width="64" height="64" rx="16" fill="#1E1F20"/>
      <g fill="none" stroke="url(#logo-g)" strokeWidth="5" strokeLinecap="round">
        <path d="M14 24h22a6 6 0 1 0-6-6"/>
        <path d="M14 34h30a6 6 0 1 1-6 6"/>
        <path d="M14 44h12"/>
      </g>
    </svg>
  )
}
