/*
SJF (Shortest Job First) CPU Scheduling — Go Implementation
============================================================
TWO VARIANTS:

1. NON-PREEMPTIVE SJF:
   When the CPU is free, pick the arrived process with the smallest Burst Time.
   Once selected, it runs to full completion — no interruption.

2. PREEMPTIVE SJF — SRTF (Shortest Remaining Time First):
   Every single time unit, pick the process with the smallest REMAINING burst time.
   If a shorter process arrives while another is running, it preempts the current one.
   This gives the optimal (minimum) average waiting time.

KEY TERMS:
  AT        — Arrival Time
  BT        — Burst Time
  Remaining — Burst time still left (used in SRTF)
  CT        — Completion Time
  TAT       — CT - AT
  WT        — TAT - BT
*/

package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Process holds all scheduling data.
type Process struct {
	PID       string
	AT        int
	BT        int
	Remaining int
	CT        int
	TAT       int
	WT        int
}

// GanttBlock is one segment of the Gantt chart.
type GanttBlock struct {
	PID   string
	Start int
	End   int
}

// tick is one time-unit event for SRTF simulation.
type tick struct {
	PID string
	T   int
}

// deepCopy returns an independent copy of a process slice.
func deepCopy(src []Process) []Process {
	dst := make([]Process, len(src))
	copy(dst, src)
	return dst
}

// ──────────────────────────────────────────────
// INPUT
// ──────────────────────────────────────────────

func getInput() []Process {
	var n int
	fmt.Print("Enter the number of processes: ")
	fmt.Scan(&n)

	processes := make([]Process, n)
	fmt.Println("\nEnter Arrival Time and Burst Time for each process:")
	for i := 0; i < n; i++ {
		processes[i].PID = fmt.Sprintf("P%d", i+1)
		fmt.Printf("  %s -> Arrival Time: ", processes[i].PID)
		fmt.Scan(&processes[i].AT)
		fmt.Printf("  %s -> Burst Time : ", processes[i].PID)
		fmt.Scan(&processes[i].BT)
		processes[i].Remaining = processes[i].BT
	}
	return processes
}

// ──────────────────────────────────────────────
// NON-PREEMPTIVE SJF
// ──────────────────────────────────────────────

// sjfNonPreemptive selects the shortest available job each time the CPU is free.
func sjfNonPreemptive(original []Process) ([]Process, []GanttBlock) {
	procs := deepCopy(original)
	n := len(procs)
	done := make([]bool, n)
	var completed []Process
	var gantt []GanttBlock
	currentTime := 0
	completedCount := 0

	for completedCount < n {
		// Find the arrived, not-done process with minimum BT.
		chosen := -1
		minBT := math.MaxInt32

		for i := 0; i < n; i++ {
			if !done[i] && procs[i].AT <= currentTime {
				if procs[i].BT < minBT ||
					(procs[i].BT == minBT && procs[i].AT < procs[chosen].AT) {
					minBT = procs[i].BT
					chosen = i
				}
			}
		}

		if chosen == -1 {
			// CPU idle — jump to the nearest future arrival.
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
		start := currentTime
		ct := currentTime + p.BT
		p.CT = ct
		p.TAT = ct - p.AT
		p.WT = p.TAT - p.BT

		gantt = append(gantt, GanttBlock{PID: p.PID, Start: start, End: ct})
		currentTime = ct
		done[chosen] = true
		completed = append(completed, *p)
		completedCount++
	}

	return completed, gantt
}

// ──────────────────────────────────────────────
// PREEMPTIVE SJF — SRTF
// ──────────────────────────────────────────────

// sjfPreemptive simulates tick-by-tick, always running the process
// with the shortest remaining time.
func sjfPreemptive(original []Process) ([]Process, []GanttBlock) {
	procs := deepCopy(original)
	n := len(procs)

	// Initialize remaining times.
	for i := range procs {
		procs[i].Remaining = procs[i].BT
	}

	currentTime := 0
	completedCount := 0

	// ganttRaw stores (pid, time) pairs for each tick.
	var ganttRaw []tick

	for completedCount < n {
		// Find process with minimum remaining time among all arrived, not-done.
		chosen := -1
		minRem := math.MaxInt32

		for i := 0; i < n; i++ {
			if procs[i].AT <= currentTime && procs[i].Remaining > 0 {
				if procs[i].Remaining < minRem ||
					(procs[i].Remaining == minRem && chosen != -1 && procs[i].AT < procs[chosen].AT) {
					minRem = procs[i].Remaining
					chosen = i
				}
			}
		}

		if chosen == -1 {
			// CPU idle this tick.
			ganttRaw = append(ganttRaw, tick{PID: "IDLE", T: currentTime})
			currentTime++
			continue
		}

		ganttRaw = append(ganttRaw, tick{PID: procs[chosen].PID, T: currentTime})
		procs[chosen].Remaining--
		currentTime++

		if procs[chosen].Remaining == 0 {
			procs[chosen].CT = currentTime
			procs[chosen].TAT = procs[chosen].CT - procs[chosen].AT
			procs[chosen].WT = procs[chosen].TAT - procs[chosen].BT
			completedCount++
		}
	}

	// Compress consecutive same-PID ticks into GanttBlocks.
	gantt := compressGantt(ganttRaw)
	return procs, gantt
}

// compressGantt merges consecutive identical PIDs into one block.
func compressGantt(raw []tick) []GanttBlock {
	if len(raw) == 0 {
		return nil
	}
	var gantt []GanttBlock
	pid := raw[0].PID
	start := raw[0].T

	for i := 1; i < len(raw); i++ {
		if raw[i].PID != pid {
			gantt = append(gantt, GanttBlock{PID: pid, Start: start, End: raw[i].T})
			pid = raw[i].PID
			start = raw[i].T
		}
	}
	gantt = append(gantt, GanttBlock{PID: pid, Start: start, End: raw[len(raw)-1].T + 1})
	return gantt
}

// ──────────────────────────────────────────────
// DISPLAY
// ──────────────────────────────────────────────

func displayResults(processes []Process, gantt []GanttBlock, title string) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("  " + title)
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("%-6s %-6s %-6s %-6s %-6s %-6s\n", "PID", "AT", "BT", "CT", "TAT", "WT")
	fmt.Println(strings.Repeat("-", 40))

	totalTAT, totalWT := 0, 0

	// Sort by PID for clean display.
	sorted := deepCopy(processes)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].PID < sorted[j].PID })

	for _, p := range sorted {
		fmt.Printf("%-6s %-6d %-6d %-6d %-6d %-6d\n",
			p.PID, p.AT, p.BT, p.CT, p.TAT, p.WT)
		totalTAT += p.TAT
		totalWT += p.WT
	}

	n := len(processes)
	fmt.Println(strings.Repeat("-", 40))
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

// ──────────────────────────────────────────────
// MAIN
// ──────────────────────────────────────────────

func main() {
	fmt.Println("========================================")
	fmt.Println("   SJF CPU SCHEDULING ALGORITHM")
	fmt.Println("   (Non-Preemptive + Preemptive/SRTF)")
	fmt.Println("========================================")

	processes := getInput()

	fmt.Println("\n--- Running Non-Preemptive SJF ---")
	npResult, npGantt := sjfNonPreemptive(processes)
	displayResults(npResult, npGantt, "NON-PREEMPTIVE SJF — RESULTS")

	fmt.Println("\n--- Running Preemptive SJF (SRTF) ---")
	pResult, pGantt := sjfPreemptive(processes)
	displayResults(pResult, pGantt, "PREEMPTIVE SJF (SRTF) — RESULTS")
}
