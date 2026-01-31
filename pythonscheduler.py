import random

class Employee:
    """
    Represents an individual employee.
    Stores their name, preference, and tracks their current work load.
    """
    def __init__(self, name, preferred_shift):
        self.name = name
        self.preferred_shift = preferred_shift  # Options: 'Morning', 'Afternoon', 'Evening'
        self.days_worked_count = 0
        # A dictionary to track which shift they are working on which day.
        # Format: { 'Monday': 'Morning', 'Tuesday': 'Evening' }
        self.daily_schedule = {} 

class Scheduler:
    """
    The main application logic. 
    Manages the roster grid and enforces constraints (Max shifts, Min staffing, etc.).
    """
    def __init__(self, employees):
        self.employees = employees
        self.days = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"]
        self.shifts = ["Morning", "Afternoon", "Evening"]
        
        # Initialize the Schedule Structure: 
        # A dictionary of dictionaries of lists -> [Day][Shift] = [List of Names]
        self.schedule = {day: {shift: [] for shift in self.shifts} for day in self.days}
        
        # Control Constraints
        self.MAX_SHIFTS_PER_WEEK = 5
        self.MIN_EMPLOYEES_PER_SHIFT = 2
        self.MAX_EMPLOYEES_PER_SHIFT = 3 # Cap to force conflict logic to run

    def run_schedule(self):
        """
        Orchestrates the scheduling process.
        Phase 1: Iterates through days and employees to assign shifts based on preferences.
        Phase 2: Checks for understaffed shifts and fills them with available workers.
        """
        print("--- Initializing Schedule Logic ---")
        
        # Phase 1: Assign based on Preferences
        for day in self.days:
            for emp in self.employees:
                # Constraint Check: Has employee reached max weekly work limit?
                if emp.days_worked_count >= self.MAX_SHIFTS_PER_WEEK:
                    continue
                
                # Constraint Check: Is employee already working a shift today?
                if day in emp.daily_schedule:
                    continue

                pref = emp.preferred_shift
                current_staff = self.schedule[day][pref]

                # Logical Branching: 
                # If the preferred shift is not full, assign them.
                # Else, trigger conflict resolution logic.
                if len(current_staff) < self.MAX_EMPLOYEES_PER_SHIFT:
                    self._assign(emp, day, pref)
                else:
                    self._handle_conflict(emp, day)

        # Phase 2: Ensure Minimum Staffing (Backfill)
        self._ensure_min_staffing()

    def _assign(self, emp, day, shift):
        """
        Helper function to commit an assignment.
        Updates the master schedule grid AND the employee's personal state.
        """
        self.schedule[day][shift].append(emp.name)
        emp.daily_schedule[day] = shift
        emp.days_worked_count += 1

    def _handle_conflict(self, emp, day):
        """
        Invoked when an employee's preferred shift is full.
        It iterates through OTHER shifts on the same day to find an open slot.
        """
        for shift in self.shifts:
            # Skip the preferred shift because we already know it is full
            if shift == emp.preferred_shift: 
                continue 
            
            # Check if this alternative shift has space
            if len(self.schedule[day][shift]) < self.MAX_EMPLOYEES_PER_SHIFT:
                self._assign(emp, day, shift)
                return # Break the loop once a spot is found
        
        # Note: If no slots are available on this day, the employee gets the day off.

    def _ensure_min_staffing(self):
        """
        Scans the entire week's schedule for shifts that have fewer than 2 employees.
        If understaffed, it loops until the requirement is met by pulling random available employees.
        """
        for day in self.days:
            for shift in self.shifts:
                # While Loop: Keep adding people until we hit the minimum (2)
                while len(self.schedule[day][shift]) < self.MIN_EMPLOYEES_PER_SHIFT:
                    
                    candidate = self._find_available_employee(day)
                    
                    if candidate:
                        self._assign(candidate, day, shift)
                    else:
                        # Break if we literally run out of eligible humans
                        break 

    def _find_available_employee(self, day):
        """
        Filters the list of employees to find valid candidates for backfilling.
        Criteria:
        1. Must not be working on the specific 'day' already.
        2. Must have worked fewer than 5 days total so far.
        Returns a random choice from the valid list or None.
        """
        available = [e for e in self.employees 
                     if day not in e.daily_schedule 
                     and e.days_worked_count < self.MAX_SHIFTS_PER_WEEK]
        
        if available:
            return random.choice(available)
        return None

    def print_schedule(self):
        """
        Formats the internal data structure into a readable ASCII table 
        and prints it to the console.
        """
        print(f"\n{'DAY':<12} | {'MORNING':<25} | {'AFTERNOON':<25} | {'EVENING':<25}")
        print("-" * 95)
        for day in self.days:
            m = ", ".join(self.schedule[day]["Morning"])
            a = ", ".join(self.schedule[day]["Afternoon"])
            e = ", ".join(self.schedule[day]["Evening"])
            print(f"{day:<12} | {m:<25} | {a:<25} | {e:<25}")

# --- Main Execution Entry Point ---
if __name__ == "__main__":
    # 1. Define Raw Data
    data = [
        ("Alice", "Morning"), ("Bob", "Morning"), ("Charlie", "Morning"), 
        ("David", "Afternoon"), ("Eve", "Afternoon"), ("Frank", "Evening"),
        ("Grace", "Evening"), ("Heidi", "Morning"), ("Ivan", "Afternoon"),
        ("Judy", "Evening"), ("Karl", "Morning"), ("Leo", "Afternoon")
    ]
    
    # 2. Instantiate Employee Objects
    emp_objects = [Employee(n, p) for n, p in data]
    
    # 3. Instantiate and Run Scheduler
    app = Scheduler(emp_objects)
    app.run_schedule()
    app.print_schedule()