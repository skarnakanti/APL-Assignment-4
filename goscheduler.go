package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// Global constants to define business rules and array sizes
const (
	MaxShiftsPerWeek  = 5
	MinStaffPerShift  = 2
	MaxStaffPerShift  = 3
)

// Employee struct acts as a data container for an individual.
// We keep track of DaysWorked (int) and a Map of which days they are busy.
type Employee struct {
	Name           string
	PreferredShift string
	DaysWorked     int
	WorkingDays    map[string]bool // Used for O(1) lookup to see if busy
}

// Schedule struct holds the state of the entire roster.
// It contains the Grid (the output) and the list of Employee pointers.
type Schedule struct {
	Grid      map[string]map[string][]string
	Employees []*Employee
	Days      []string
	Shifts    []string
}

// NewSchedule is a constructor function.
// It initializes the Schedule struct and allocates memory for the maps.
func NewSchedule(emps []*Employee) *Schedule {
	s := &Schedule{
		Employees: emps,
		Days:      []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"},
		Shifts:    []string{"Morning", "Afternoon", "Evening"},
		Grid:      make(map[string]map[string][]string),
	}

	// Initialize the nested maps for every day and shift
	for _, day := range s.Days {
		s.Grid[day] = make(map[string][]string)
		for _, shift := range s.Shifts {
			s.Grid[day][shift] = []string{}
		}
	}
	return s
}

// Run is the main controller method.
// It executes the scheduling logic in two distinct passes:
// 1. Preference Pass: Assigns users based on what they want.
// 2. Minimum Staffing Pass: Fills gaps to meet company requirements.
func (s *Schedule) Run() {
	// Pass 1: Preferences
	for _, day := range s.Days {
		for _, emp := range s.Employees {
			// Check Constraint: Max 5 days a week
			if emp.DaysWorked >= MaxShiftsPerWeek {
				continue
			}
			// Check Constraint: Employee can only work 1 shift per day
			if emp.WorkingDays[day] {
				continue
			}

			currentCount := len(s.Grid[day][emp.PreferredShift])

			// Logic: If there is room in their preferred shift, add them.
			// Otherwise, call HandleConflict to find a spot elsewhere.
			if currentCount < MaxStaffPerShift {
				s.Assign(emp, day, emp.PreferredShift)
			} else {
				s.HandleConflict(emp, day)
			}
		}
	}

	// Pass 2: Ensure Minimums
	s.EnsureMinStaffing()
}

// Assign is a helper method that updates the data structures.
// It appends the name to the Grid and updates the Employee's internal counters.
func (s *Schedule) Assign(emp *Employee, day string, shift string) {
	s.Grid[day][shift] = append(s.Grid[day][shift], emp.Name)
	emp.WorkingDays[day] = true
	emp.DaysWorked++
}

// HandleConflict is called when a preferred shift is full.
// It loops through the other available shifts on that specific day.
// If an open slot is found, the employee is assigned there.
func (s *Schedule) HandleConflict(emp *Employee, day string) {
	for _, shift := range s.Shifts {
		// Skip the one we already know is full
		if shift == emp.PreferredShift {
			continue
		}
		// If this alternative shift has space, assign and return immediately
		if len(s.Grid[day][shift]) < MaxStaffPerShift {
			s.Assign(emp, day, shift)
			return 
		}
	}
}

// EnsureMinStaffing guarantees that every shift has at least 2 people.
// It loops through every slot in the grid and checks the count.
// If count < 2, it hunts for a random available employee to fill the gap.
func (s *Schedule) EnsureMinStaffing() {
	// Seed random number generator
	rand.Seed(time.Now().UnixNano())

	for _, day := range s.Days {
		for _, shift := range s.Shifts {
			// 'While' loop equivalent in Go
			for len(s.Grid[day][shift]) < MinStaffPerShift {
				candidate := s.FindAvailableEmployee(day)
				if candidate != nil {
					s.Assign(candidate, day, shift)
				} else {
					// Stop if we cannot find anyone eligible
					break 
				}
			}
		}
	}
}

// FindAvailableEmployee searches the employee list for a valid candidate.
// A candidate is valid if:
// 1. They are not working that day.
// 2. They have not reached the 5-day limit.
// Returns a pointer to a random valid Employee, or nil.
func (s *Schedule) FindAvailableEmployee(day string) *Employee {
	candidates := []*Employee{}
	
	// Filter logic
	for _, emp := range s.Employees {
		if !emp.WorkingDays[day] && emp.DaysWorked < MaxShiftsPerWeek {
			candidates = append(candidates, emp)
		}
	}

	// Random selection logic
	if len(candidates) > 0 {
		randomIndex := rand.Intn(len(candidates))
		return candidates[randomIndex]
	}
	return nil
}

// Print formats the Schedule grid into a neat table and outputs to Stdout.
func (s *Schedule) Print() {
	fmt.Printf("\n%-12s | %-25s | %-25s | %-25s\n", "DAY", "MORNING", "AFTERNOON", "EVENING")
	fmt.Println(strings.Repeat("-", 95))
	
	for _, day := range s.Days {
		m := strings.Join(s.Grid[day]["Morning"], ", ")
		a := strings.Join(s.Grid[day]["Afternoon"], ", ")
		e := strings.Join(s.Grid[day]["Evening"], ", ")
		fmt.Printf("%-12s | %-25s | %-25s | %-25s\n", day, m, a, e)
	}
}

// main is the entry point of the executable.
// It sets up the raw data, creates the structs, and runs the application.
func main() {
	// Anonymous struct slice for input data
	raw := []struct{ Name, Pref string }{
		{"Alice", "Morning"}, {"Bob", "Morning"}, {"Charlie", "Morning"},
		{"David", "Afternoon"}, {"Eve", "Afternoon"}, {"Frank", "Evening"},
		{"Grace", "Evening"}, {"Heidi", "Morning"}, {"Ivan", "Afternoon"},
		{"Judy", "Evening"}, {"Karl", "Morning"}, {"Leo", "Afternoon"},
	}

	// Create pointers for employees
	var employees []*Employee
	for _, r := range raw {
		employees = append(employees, &Employee{
			Name:           r.Name,
			PreferredShift: r.Pref,
			DaysWorked:     0,
			WorkingDays:    make(map[string]bool),
		})
	}

	// Initialize and Run
	app := NewSchedule(employees)
	app.Run()
	app.Print()
}