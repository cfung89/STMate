package model

import (
	"container/heap"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Route is user saved journey, diff from an STM transit line
type Route struct {
	ID          uuid.UUID   `json:"id"`
	UserID      uuid.UUID   `json:"user_id"`
	Origin      string      `json:"origin"`
	Destination string      `json:"destination"`
	Steps       []RouteStep `json:"steps"`
	Transfers   int         `json:"transfers"`
	CreatedAt   time.Time   `json:"created_at"`
}

type RouteStep struct {
	Station   string `json:"station"`
	Line      string `json:"line"`
	Direction string `json:"direction"`
}

// STM Metro Lines in sequential order
var metroLines = map[string][]string{
	"Orange": {
		"Côte-Vertu", "Du Collège", "De la Savane", "Namur", "Plamondon",
		"Côte-Sainte-Catherine", "Snowdon", "Villa-Maria", "Vendôme", "Place-Saint-Henri",
		"Lionel-Groulx", "Georges-Vanier", "Lucien-L'Allier", "Bonaventure", "Square-Victoria-OACI",
		"Place-d'Armes", "Champ-de-Mars", "Berri-UQAM", "Sherbrooke", "Mont-Royal",
		"Laurier", "Rosemont", "Beaubien", "Jean-Talon", "Jarry",
		"Crémazie", "Sauvé", "Henri-Bourassa", "Cartier", "De la Concorde", "Montmorency",
	},
	"Green": {
		"Angrignon", "Monk", "Jolicoeur", "Verdun", "De l'Église",
		"LaSalle", "Charlevoix", "Lionel-Groulx", "Atwater", "Guy-Concordia",
		"Peel", "McGill", "Place-des-Arts", "Saint-Laurent", "Berri-UQAM",
		"Beaudry", "Papineau", "Frontenac", "Préfontaine", "Joliette",
		"Pie-IX", "Viau", "Assomption", "Cadillac", "Langelier",
		"Radisson", "Honoré-Beaugrand",
	},
	"Blue": {
		"Snowdon", "Côte-des-Neiges", "Université-de-Montréal", "Édouard-Montpetit",
		"Outremont", "Acadie", "Parc", "De Castelnau", "Jean-Talon",
		"Fabre", "D'Iberville", "Saint-Michel",
	},
	"Yellow": {
		"Berri-UQAM", "Jean-Drapeau", "Longueuil-Université-de-Sherbrooke",
	},
}

type state struct {
	station string
	line    string
}

type edge struct {
	to        state
	stops     int
	transfers int
	direction string
}

type item struct {
	state     state
	stops     int
	transfers int
	path      []RouteStep
	index     int
}

// priorityQueue orders paths by least stops first, then least transfers
type priorityQueue []*item

func (pq priorityQueue) Len() int { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool {
	if pq[i].stops != pq[j].stops {
		return pq[i].stops < pq[j].stops
	}
	return pq[i].transfers < pq[j].transfers
}
func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}
func (pq *priorityQueue) Push(x any) {
	n := len(*pq)
	it := x.(*item)
	it.index = n
	*pq = append(*pq, it)
}
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := len(old)
	it := old[n-1]
	old[n-1] = nil
	it.index = -1
	*pq = old[0 : n-1]
	return it
}

// buildGraph constructs the state-space graph for the STM network
func buildGraph() map[state][]edge {
	adj := make(map[state][]edge)
	stationLines := make(map[string][]string)

	for line, stations := range metroLines {
		terminusStart := stations[0]
		terminusEnd := stations[len(stations)-1]

		for i, st := range stations {
			stationLines[st] = append(stationLines[st], line)
			curr := state{station: st, line: line}

			// Move forward toward terminusEnd
			if i+1 < len(stations) {
				next := state{station: stations[i+1], line: line}
				adj[curr] = append(adj[curr], edge{
					to: next, stops: 1, transfers: 0, direction: terminusEnd,
				})
			}
			// Move backward toward terminusStart
			if i-1 >= 0 {
				prev := state{station: stations[i-1], line: line}
				adj[curr] = append(adj[curr], edge{
					to: prev, stops: 1, transfers: 0, direction: terminusStart,
				})
			}
		}
	}

	// Add transfer edges at interchange stations (Berri-UQAM, Lionel-Groulx, Jean-Talon, Snowdon)
	for st, lines := range stationLines {
		if len(lines) > 1 {
			for _, l1 := range lines {
				for _, l2 := range lines {
					if l1 != l2 {
						from := state{station: st, line: l1}
						to := state{station: st, line: l2}
						adj[from] = append(adj[from], edge{
							to: to, stops: 0, transfers: 1, direction: "",
						})
					}
				}
			}
		}
	}

	return adj
}

// normalizeStation matches station names case-insensitively and ignores leading/trailing spaces
func normalizeStation(input string) (string, bool) {
	cleaned := strings.TrimSpace(input)
	if cleaned == "" {
		return "", false
	}
	for _, stations := range metroLines {
		for _, st := range stations {
			if strings.EqualFold(st, cleaned) {
				return st, true
			}
		}
	}
	return "", false
}

func NewRoute(userID uuid.UUID, origin, destination string) *Route {
	normOrigin, okOrigin := normalizeStation(origin)
	normDest, okDest := normalizeStation(destination)

	// Always return a non-nil Route struct; leave Steps empty if invalid or same station
	if userID == uuid.Nil || !okOrigin || !okDest || normOrigin == normDest {
		if !okOrigin {
			normOrigin = strings.TrimSpace(origin)
		}
		if !okDest {
			normDest = strings.TrimSpace(destination)
		}
		return &Route{
			ID:          uuid.New(),
			UserID:      userID,
			Origin:      normOrigin,
			Destination: normDest,
			Steps:       []RouteStep{},
			Transfers:   0,
			CreatedAt:   time.Now(),
		}
	}

	if normOrigin == normDest {
		return &Route{
			ID:          uuid.New(),
			UserID:      userID,
			Origin:      normOrigin,
			Destination: normDest,
			Steps:       []RouteStep{},
			Transfers:   0,
			CreatedAt:   time.Now(),
		}
	}

	graph := buildGraph()
	pq := &priorityQueue{}
	heap.Init(pq)

	for line, stations := range metroLines {
		for _, st := range stations {
			if st == normOrigin {
				heap.Push(pq, &item{
					state:     state{station: normOrigin, line: line},
					stops:     0,
					transfers: 0,
					path:      []RouteStep{},
				})
			}
		}
	}

	type cost struct{ stops, transfers int }
	bestCost := make(map[state]cost)

	for pq.Len() > 0 {
		curr := heap.Pop(pq).(*item)

		if prevBest, seen := bestCost[curr.state]; seen {
			if prevBest.stops < curr.stops || (prevBest.stops == curr.stops && prevBest.transfers <= curr.transfers) {
				continue
			}
		}
		bestCost[curr.state] = cost{curr.stops, curr.transfers}

		if curr.state.station == normDest {
			return &Route{
				ID:          uuid.New(),
				UserID:      userID,
				Origin:      normOrigin,
				Destination: normDest,
				Steps:       curr.path,
				Transfers:   curr.transfers,
				CreatedAt:   time.Now(),
			}
		}

		for _, e := range graph[curr.state] {
			newStops := curr.stops + e.stops
			newTransfers := curr.transfers + e.transfers

			if prevBest, seen := bestCost[e.to]; seen {
				if prevBest.stops < newStops || (prevBest.stops == newStops && prevBest.transfers <= newTransfers) {
					continue
				}
			}

			newPath := make([]RouteStep, len(curr.path))
			copy(newPath, curr.path)

			if e.stops > 0 {
				if len(newPath) == 0 {
					newPath = append(newPath, RouteStep{
						Station:   curr.state.station,
						Line:      curr.state.line,
						Direction: e.direction,
					})
				}
				newPath = append(newPath, RouteStep{
					Station:   e.to.station,
					Line:      e.to.line,
					Direction: e.direction,
				})
			} else if len(newPath) > 0 {
				newPath[len(newPath)-1].Line = e.to.line
			}

			heap.Push(pq, &item{
				state:     e.to,
				stops:     newStops,
				transfers: newTransfers,
				path:      newPath,
			})
		}
	}

	return nil
}
