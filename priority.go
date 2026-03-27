/*
Non-Preemptive Priority CPU Scheduling — Go Implementation
===========================================================
CONCEPT:
  Each process has a priority number.
  Convention: LOWER number = HIGHER priority (e.g., 1 runs before 5).

  When the CPU is free, it picks the highest-priority (lowest number)
  process from all currently arrived processes.
  Once selected, the process runs to completion — non-preemptive.

  Tie-breaking: if two processes share a priority, the one that arrived
  earlier (lower AT) is chosen first.

RISK — Starvation:
  Low-priority processes may wait forever if high-priority ones keep arriving.
  The fix is "aging" (gradually boosting priority over time), but that is
  outside the scope of this basic implementation.

KEY TERMS:
  AT  — Arrival Time
  BT  — Burst Time
  PR  — Priority (lower = more urgent)
  CT  — Completion Time
  TAT — CT - AT
  WT  — TAT - BT
*/

package main

import (
	"fmt"
	"math"
	"strings"
)

// Process holds all scheduling fields.
type Process struct {
	PID   string
	AT    int
	BT    int
	PR    int // Priority — lower number = higher urgency
	Start int
	CT    int
	TAT   int
	WT    int
}

// GanttBlock is one segment of the Gantt chart.
type GanttBlock struct {
	PID   string
	Start int
	End   int
}

// getInput reads processes including priority from stdin.
func getInput() []Process {
	var n int
	fmt.Print("Enter the number of processes: ")
	fmt.Scan(&n)

	fmt.Println("\nEnter Arrival Time, Burst Time, and Priority for each process:")
	fmt.Println("(Lower priority number = Higher priority, e.g., 1 is highest)")

	processes := make([]Process, n)
	for i := 0; i < n; i++ {
		processes[i].PID = fmt.Sprintf("P%d", i+1)
		fmt.Printf("  %s -> Arrival Time : ", processes[i].PID)
		fmt.Scan(&processes[i].AT)
		fmt.Printf("  %s -> Burst Time  : ", processes[i].PID)
		fmt.Scan(&processes[i].BT)
		fmt.Printf("  %s -> Priority    : ", processes[i].PID)
		fmt.Scan(&processes[i].PR)
	}
	return processes
}

// prioritySchedule implements non-preemptive priority scheduling.
//
// Algorithm:
//  1. Build a "not done" set of all processes.
//  2. When CPU is free, scan all arrived processes and pick
//     the one with the lowest PR number.
//  3. Tie → choose by earliest AT (FCFS among equals).
//  4. Run it to completion, update currentTime.
func prioritySchedule(original []Process) ([]Process, []GanttBlock) {
	procs := make([]Process, len(original))
	copy(procs, original)
	n := len(procs)

	done := make([]bool, n)
	var completed []Process
	var gantt []GanttBlock
	currentTime := 0
	completedCount := 0

	for completedCount < n {
		chosen := -1
		minPR := math.MaxInt32

		for i := 0; i < n; i++ {
			if done[i] || procs[i].AT > currentTime {
				continue
			}
			if procs[i].PR < minPR ||
				(procs[i].PR == minPR && chosen != -1 && procs[i].AT < procs[chosen].AT) {
				minPR = procs[i].PR
				chosen = i
			}
		}

		if chosen == -1 {
			// CPU idle — jump to the next arrival.
			nextAT := math.MaxInt32
			for i := 0; i < n; i++ {
				if !done[i] && procs[i].AT < nextAT {
					nextAT = procs[i].AT
				}
			}
			currentTime = nextAT
			continue
		}

		p := &procs[chosen]
		p.Start = currentTime
		p.CT = currentTime + p.BT
		p.TAT = p.CT - p.AT
		p.WT = p.TAT - p.BT

		gantt = append(gantt, GanttBlock{PID: p.PID, Start: p.Start, End: p.CT})
		currentTime = p.CT
		done[chosen] = true
		completed = append(completed, *p)
		completedCount++
	}

	return completed, gantt
}

// displayResults prints table and Gantt chart.
func displayResults(processes []Process, gantt []GanttBlock) {
	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("  NON-PREEMPTIVE PRIORITY SCHEDULING — RESULTS")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Printf("%-6s %-6s %-6s %-6s %-8s %-6s %-6s %-6s\n",
		"PID", "AT", "BT", "PR", "Start", "CT", "TAT", "WT")
	fmt.Println(strings.Repeat("-", 55))

	totalTAT, totalWT := 0, 0
	for _, p := range processes { // execution order
		fmt.Printf("%-6s %-6d %-6d %-6d %-8d %-6d %-6d %-6d\n",
			p.PID, p.AT, p.BT, p.PR, p.Start, p.CT, p.TAT, p.WT)
		totalTAT += p.TAT
		totalWT += p.WT
	}

	n := len(processes)
	fmt.Println(strings.Repeat("-", 55))
	fmt.Printf("\nAverage Turnaround Time : %.2f\n", float64(totalTAT)/float64(n))
	fmt.Printf("Average Waiting Time    : %.2f\n", float64(totalWT)/float64(n))
	printGantt(gantt)
}

func printGantt(gantt []GanttBlock) {
	fmt.Println("\n--- Gantt Chart ---")
	bar, timeline := "", ""
	for _, g := range gantt {
		dur := g.End - g.Start
		w := dur + 2
		if len(g.PID)+2 > w {
			w = len(g.PID) + 2
		}
		bar += "|" + center(g.PID, w)
		timeline += fmt.Sprintf("%-*d ", w, g.Start)
	}
	bar += "|"
	timeline += fmt.Sprintf("%d", gantt[len(gantt)-1].End)
	fmt.Println(bar)
	fmt.Println(timeline)
	fmt.Println()
}

func center(s string, width int) string {
	if len(s) >= width {
		return s
	}
	total := width - len(s)
	left := total / 2
	right := total - left
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
}

func main() {
	fmt.Println("================================================")
	fmt.Println("   NON-PREEMPTIVE PRIORITY SCHEDULING")
	fmt.Println("   (Lower Priority Number = Higher Urgency)")
	fmt.Println("================================================")

	processes := getInput()
	scheduled, gantt := prioritySchedule(processes)
	displayResults(scheduled, gantt)
}
