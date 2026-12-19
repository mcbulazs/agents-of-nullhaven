package sim

// Every number that playtesting may change lives here.

const (
	// TicksPerSecond is the simulation rate.
	TicksPerSecond = 10

	// StartW, StartH is the starting floor.
	StartW, StartH = 16, 12
	// MaxSize caps the floor's width and height (research grows it; snapshots are checked).
	MaxSize = 256

	// TileLen is the length of one belt tile in progress units.
	TileLen = 1000
	// BeltSpeed is how far an item moves per tick: 8 ticks per tile.
	BeltSpeed = 125
	// BeltSpacing is the minimum gap between items on a belt.
	BeltSpacing = 250

	// IntakeEvery is how often an intake port puts an item out: every 5 ticks.
	IntakeEvery = 5
	// IntakeQueueMax caps a session's waiting items; more are dropped.
	IntakeQueueMax = 500

	// PerEvent is how many items one tool call gives.
	PerEvent = 2
	// FullRate and HalfRate are events per session in a trailing minute: past FullRate
	// an event gives half (rounded by a carry), past HalfRate nothing. Keeps runaway
	// loops from flooding the factory.
	FullRate, HalfRate = 60, 120
	// RateWindow is that trailing window in milliseconds.
	RateWindow = 60_000
)

// toolItems maps Claude Code tool names to the raw material they give. Any other tool
// (MCP tools and the like) gives copper ore; a failed call gives slag.
var toolItems = map[string]Item{
	"Edit": IronOre, "MultiEdit": IronOre, "Write": IronOre, "NotebookEdit": IronOre,
	"Read": CopperOre, "Grep": CopperOre, "Glob": CopperOre, "LS": CopperOre,
	"Bash": Coal, "BashOutput": Coal, "PowerShell": Coal,
	"WebSearch": Crystal, "WebFetch": Crystal, "Task": Crystal, "Agent": Crystal,
}

// Recipe turns inputs into outputs in Ticks ticks.
type Recipe struct {
	Name  string
	In    Counts
	Out   Counts
	Ticks int
}

func counts(kv ...any) Counts {
	var c Counts
	for i := 0; i < len(kv); i += 2 {
		c[kv[i].(Item)] = kv[i+1].(int)
	}
	return c
}

// SmelterRecipes run in a smelter; it picks one by what it has in stock.
var SmelterRecipes = []Recipe{
	{Name: "iron_plate", In: counts(IronOre, 1), Out: counts(IronPlate, 1), Ticks: 2 * TicksPerSecond},
	{Name: "copper_wire", In: counts(CopperOre, 1), Out: counts(CopperWire, 1), Ticks: 2 * TicksPerSecond},
}

// AssemblerRecipes are picked per assembler by the player.
var AssemblerRecipes = []Recipe{
	{Name: "gear", In: counts(IronPlate, 2), Out: counts(Gear, 1), Ticks: 3 * TicksPerSecond},
	{Name: "circuit", In: counts(IronPlate, 1, CopperWire, 2), Out: counts(Circuit, 1), Ticks: 5 * TicksPerSecond},
	{Name: "lens", In: counts(Crystal, 1, Circuit, 1), Out: counts(Lens, 1), Ticks: 8 * TicksPerSecond},
}

func assemblerRecipe(name string) (Recipe, bool) {
	for _, r := range AssemblerRecipes {
		if r.Name == name {
			return r, true
		}
	}
	return Recipe{}, false
}

// StartCredits is what a new factory (or one saved before credits existed) starts with.
const StartCredits = 400

// Costs is what placing a piece costs; removing it refunds the same. Belts, splitters
// and mergers are free. Intakes are the game's.
var Costs = [numKinds]int{Smelter: 80, Assembler: 120, Dock: 150, Recycler: 100, Boiler: 80, Storage: 60}

// Prices is what one shipped item pays.
var Prices = counts(IronOre, 0, CopperOre, 0, Coal, 0, Crystal, 2,
	IronPlate, 1, CopperWire, 1, Gear, 5, Circuit, 25, Lens, 80)

const (
	// BoilerCoalMax is how much coal a boiler holds.
	BoilerCoalMax = 10
	// BoilerBurnTicks is how long one coal keeps a boiler lit: 10 s.
	BoilerBurnTicks = 10 * TicksPerSecond
	// BoilerReach is how many cells around its footprint a lit boiler powers
	// (a 6×6 square for the 2×2 boiler).
	BoilerReach = 2
	// UnpoweredEvery: a machine without power works one tick in this many (25%).
	UnpoweredEvery = 4
)

const (
	// RecyclerBuffer is how much slag a recycler holds waiting.
	RecyclerBuffer = 10
	// RecycleCredits is what one recycled slag pays, at once.
	RecycleCredits = 1
	// StorageMax is how many items a storage holds.
	StorageMax = 50
)

// RecyclerRecipes: a recycler takes slag in and pays for it (see World.recycled).
var RecyclerRecipes = []Recipe{
	{Name: "recycle", In: counts(Slag, 1), Ticks: 1 * TicksPerSecond},
}

// Research costs in RP (Penpot 02 · Research; the first three are picked here since
// Penpot shows them already unlocked).
const (
	CostSorterFilters = 6
	CostCircuits      = 8
	CostCrystalLens   = 20
	CostFasterBelts1  = 8
	CostRecycler2     = 12
	CostOverflowValve = 16
	CostExpansion1    = 10
	CostOrderSlot4    = 12
	CostNewSite       = 60

	// BeltSpeedFast is BeltSpeed with Faster belts I (+50%).
	BeltSpeedFast = 188
	// ExpandW, ExpandH is the floor after Expansion I.
	ExpandW, ExpandH = 20, 16
	// RecycleOreEvery: with Recycler II, every this many slag give one iron ore.
	RecycleOreEvery = 2
	// OverflowTicks: with Overflow valve, a belt's front item stuck this long (2 s)
	// spills into the nearest storage within OverflowReach cells.
	OverflowTicks = 2 * TicksPerSecond
	OverflowReach = 6
)

// Orders. Sizes and rewards are a first guess for playtesting (Penpot examples:
// 30 gears in 3 turns → ₵400 · RP 6, 12 circuits → ₵900 · RP 14, 50 slag → ₵150 · RP 4).
const (
	OrderMinTurns, OrderMaxTurns = 3, 6
	// OrderBonusPct: a ship order pays this share of its goods' price on top of
	// the shipping pay itself.
	OrderBonusPct = 400
	// OrderMinRP plus one RP per OrderValuePerRP ₵ of goods.
	OrderMinRP      = 4
	OrderValuePerRP = 25
	// Recycle orders pay OrderSlagCredits ₵ per slag and one RP per OrderSlagPerRP.
	OrderSlagCredits = 3
	OrderSlagPerRP   = 20
	// OrderSeed starts the order generator of a new world.
	OrderSeed uint64 = 0x9E3779B97F4A7C15
)

// OrderPerTurn is how many of an item an order asks per turn it gives.
var OrderPerTurn = counts(Gear, 5, IronPlate, 10, CopperWire, 10, Slag, 6, Circuit, 2, Lens, 1)
