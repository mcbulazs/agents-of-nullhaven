// Mirrors the Go JSON: internal/live/proto.go, internal/factory/feed.go, internal/sim.

export type Dir = "N" | "E" | "S" | "W";

export type Kind =
  | "conveyor"
  | "splitter"
  | "merger"
  | "smelter"
  | "assembler"
  | "dock"
  | "intake"
  | "recycler"
  | "boiler"
  | "storage";

export type ItemName =
  | "iron_ore"
  | "copper_ore"
  | "coal"
  | "crystal"
  | "slag"
  | "iron_plate"
  | "copper_wire"
  | "gear"
  | "circuit";

/** Amount per item; zeros are left out by the server. */
export type Counts = Partial<Record<ItemName, number>>;

export interface BeltItem {
  item: ItemName;
  pos: number; // 0 = just entered, TileLen = at the front edge
  in?: number; // tick it entered
}

export interface Machine {
  in: Counts;
  out: Counts;
  job?: string;
  left?: number;
  next?: number;
  next_out?: number;
}

export interface Piece {
  id: number;
  kind: Kind;
  x: number;
  y: number;
  dir: Dir;
  recipe?: string;
  session?: string;
  items?: BeltItem[]; // conveyor, front-most first
  hold?: ItemName; // splitter
  slots?: (ItemName | "")[]; // merger: left, back, right
  next?: number;
  machine?: Machine; // smelter, assembler
  stock?: Counts; // dock
}

export interface Session {
  id: string;
  open: boolean;
  ended: boolean;
  queue: number;
  turn: Counts;
  machine: string;
  project: string;
  opened_at: number; // unix ms, 0 if never
}

export interface FeedEntry {
  id: number;
  at: string; // RFC 3339
  session: string;
  hook: string;
  tool?: string;
  ok: boolean;
  item?: ItemName;
  n: number;
  shipped: Counts;
}

export interface Hello {
  type: "hello";
  w: number;
  h: number;
  tick: number;
  running: boolean;
  pieces: Piece[];
  sessions: Session[];
  counts: Counts;
  credits: number;
  rp: number;
  feed: FeedEntry[];
}

export interface Diff {
  type: "diff";
  tick: number;
  running: boolean;
  pieces: Piece[]; // changed or new
  removed: number[];
  sessions: Session[];
  counts: Counts;
}

export interface FeedMsg {
  type: "feed";
  entries: FeedEntry[];
}

export interface Done {
  type: "done";
  session: string;
  machine: string;
  project: string;
}

/** req is echoed as sent (absent if the server could not read it); id is the new piece on place. */
export interface Ack {
  type: "ack";
  req?: number;
  ok: boolean;
  error?: string;
  id?: number;
}

export type ServerMsg = Hello | Diff | FeedMsg | Done | Ack;

export type Command =
  | { type: "place"; kind: Kind; x: number; y: number; dir: Dir; recipe?: string }
  | { type: "rotate"; id: number }
  | { type: "remove"; id: number }
  | { type: "move"; id: number; x: number; y: number }
  | { type: "recipe"; id: number; recipe: string };

export type ClientMsg = Command & { req: number };

/** Kinds the player can place (intakes belong to the game). */
export const BUILDABLE: readonly Kind[] = [
  "conveyor",
  "splitter",
  "merger",
  "smelter",
  "assembler",
  "dock",
  "recycler",
  "boiler",
  "storage",
];
