# Employee Shift Scheduler

## Overview
This project implements an automated employee scheduling system in two languages: **Python** and **Go**. It assigns shifts based on employee preferences while adhering to constraints (Max 5 days/week, Min 2 employees/shift) and resolving conflicts when shifts are overbooked.

## Constraints & Logic
1.  **Max Shifts:** Employees cannot work more than 5 days.
2.  **Daily Limit:** Max 1 shift per day.
3.  **Conflict Resolution:** If a preferred shift is full (Max 3), the employee is moved to another slot.
4.  **Backfilling:** If a shift has fewer than 2 employees, random available employees are assigned.

## How to Run

### Python Version
**Prerequisite:** Python 3.x installed.
1. Navigate to the directory.
2. Run: `pythonscheduler.py`
3. The schedule will print to the console.

### Go Version
**Prerequisite:** Go installed.
1. Navigate to the directory.
2. Run: `goscheduler.go`
3. The schedule will print to the console.

## Sample Output
DAY          | MORNING                   | AFTERNOON                 | EVENING                  
-----------------------------------------------------------------------------------------------
Monday       | Alice, Bob, Heidi         | David, Eve, Charlie       | Frank, Grace, Judy       
Tuesday      | Alice, Bob, Heidi         | David, Eve, Karl          | Frank, Grace, Judy       
