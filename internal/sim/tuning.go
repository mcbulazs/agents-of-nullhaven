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
}

func assemblerRecipe(name string) (Recipe, bool) {
	for _, r := range AssemblerRecipes {
		if r.Name == name {
			return r, true
		}
	}
	return Recipe{}, false
}
