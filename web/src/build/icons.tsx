import type { Kind } from "../proto";

const AMBER = "#FFB547";
const STROKE = "#8A93A3";
const ORANGE = "#E0874F";

/** Small stand-ins for the floor drawings, 32x32. */
export function ToolIcon({ kind }: { kind: Kind }) {
  const frame = <rect x="3" y="3" width="26" height="26" rx="4" fill="#1E222B" stroke="#2A2F3A" />;
  let body: React.ReactNode;
  switch (kind) {
    case "conveyor":
      body = (
        <>
          <rect x="1" y="9" width="30" height="14" fill="#1E222B" stroke="#2A2F3A" />
          <path d="M6 12l4 4-4 4M13 12l4 4-4 4M20 12l4 4-4 4" fill="none" stroke={STROKE} strokeWidth="1.6" />
        </>
      );
      break;
    case "splitter":
      body = (
        <>
          <circle cx="16" cy="16" r="6" fill="#171A21" stroke={AMBER} strokeWidth="1.5" />
          <circle cx="16" cy="16" r="2.4" fill={AMBER} />
          <path d="M16 3v6M16 23v6M23 16h6" stroke={STROKE} strokeWidth="2" />
        </>
      );
      break;
    case "merger":
      body = (
        <>
          <circle cx="16" cy="16" r="6" fill="#171A21" stroke={STROKE} strokeWidth="1.5" />
          <circle cx="16" cy="16" r="2.4" fill={STROKE} />
          <path d="M16 3v6M16 23v6M3 16h6" stroke={STROKE} strokeWidth="2" />
        </>
      );
      break;
    case "smelter":
      body = (
        <>
          {frame}
          <circle cx="16" cy="15" r="6" fill={ORANGE} />
          <rect x="6" y="25" width="20" height="2" fill={ORANGE} />
        </>
      );
      break;
    case "assembler":
      body = (
        <>
          {frame}
          <circle cx="16" cy="16" r="7" fill="none" stroke="#E8EAEE" strokeWidth="3" />
          <rect x="6" y="25" width="20" height="2" fill="#4ADE80" />
        </>
      );
      break;
    case "recycler":
      body = (
        <>
          {frame}
          <circle cx="16" cy="16" r="7" fill="none" stroke="#C9822F" strokeWidth="3" strokeDasharray="30 6" />
        </>
      );
      break;
    case "boiler":
      body = (
        <>
          {frame}
          <path d="M10 9v5M16 9v5M22 9v5" stroke={STROKE} strokeWidth="2" />
          <rect x="9" y="17" width="14" height="6" rx="1" fill={AMBER} />
        </>
      );
      break;
    case "storage":
      body = (
        <>
          {frame}
          <rect x="8" y="8" width="16" height="16" fill="none" stroke={STROKE} strokeWidth="1.6" />
          <path d="M8 8l16 16M24 8L8 24" stroke={STROKE} strokeWidth="1.6" />
        </>
      );
      break;
    default:
      body = (
        <>
          {frame}
          <rect x="6" y="4" width="20" height="3" fill="#F5C518" />
          <path d="M16 25V11M11 16l5-5 5 5" fill="none" stroke="#4ADE80" strokeWidth="2" />
        </>
      );
  }
  return (
    <svg viewBox="0 0 32 32" width="32" height="32" aria-hidden="true">
      {body}
    </svg>
  );
}
