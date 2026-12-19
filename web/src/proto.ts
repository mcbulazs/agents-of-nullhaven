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
  | "circuit"
  | "lens";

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
  machine?: Machine; // smelter, assembler, recycler
  stock?: Counts; // dock
  fuel?: Fuel; // boiler
  store?: ItemName[]; // storage, oldest first
  filter?: (ItemName | "")[]; // splitter: left, front, right ("" = any)
  stuck?: number; // conveyor: ticks its front item has waited
  powered?: boolean; // machines that need power
}

export interface Fuel {
  coal?: number;
  burn?: number; // ticks left on the coal burning now
  lit?: boolean;
}

export type OrderKind = "ship" | "recycle";

export interface Order {
  id: number;
  kind: OrderKind;
  item: ItemName;
  target: number;
  progress: number;
  turns: number; // turn ends left, this one included
  credits: number;
  rp: number;
}

export interface ResearchNode {
  id: string;
  name: string;
  text: string;
  cost: number;
  needs?: string[];
  later?: boolean; // shown, not researchable yet
}

export interface Recipe {
  name: string;
  in: Counts;
  out: Counts;
  ticks: number;
  needs?: string; // research node
}

export interface Catalog {
  costs: Partial<Record<Kind, number>>; // free kinds left out
  prices: Counts;
  tree: ResearchNode[];
  recipes: Recipe[]; // assembler recipes
}

/** Game state that hello and diff both carry. */
export interface Game {
  w: number;
  h: number;
  credits: number;
  rp: number;
  orders: Order[];
  research: string[]; // unlocked node ids
  belt_speed: number;
  power: { powered: number; total: number };
  throughput: number; // items into docks in the last minute of factory time
}

export interface Calls {
  edit?: number;
  read?: number;
  bash?: number;
  web?: number;
  other?: number;
  failed?: number;
}

export interface OrderResult {
  order: Order;
  before: number;
  paid: boolean;
  expired: boolean;
}

export interface Report {
  session: string;
  duration_ms: number;
  calls: Calls;
  gave: Counts;
  shipped: Counts;
  ship_credits: number;
  settled: { orders: OrderResult[] | null; credits: number; rp: number };
  credits: number;
  rp: number;
  headline: string;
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

export interface Hello extends Game {
  type: "hello";
  tick: number;
  running: boolean;
  pieces: Piece[];
  sessions: Session[];
  counts: Counts;
  catalog: Catalog;
  feed: FeedEntry[];
}

export interface Diff extends Game {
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
  report?: Report;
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
  | { type: "recipe"; id: number; recipe: string }
  | { type: "research"; node: string }
  | { type: "filter"; id: number; out: 0 | 1 | 2; item: ItemName | "" };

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
