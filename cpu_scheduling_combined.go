/*
CPU Scheduling Algorithms — Combined Go Script
================================================
All four algorithms in one file with an interactive menu.

Menu options:
  1. FCFS   — First Come First Serve (Non-Preemptive)
  2. SJF    — Shortest Job First (Non-Preemptive + Preemptive/SRTF)
  3. Priority Scheduling (Non-Preemptive, lower number = higher priority)
  4. Round Robin (Preemptive, user-defined time quantum)
  5. Run ALL algorithms on a single input
  6. Exit

Run with:
  go run cpu_scheduling_combined.go

Author: Assignment 5 — OS Lab
*/

package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ══════════════════════════════════════════════════════════
//  SHARED DATA TYPES
// ══════════════════════════════════════════════════════════

// Process holds all scheduling fields for one process.
type Process struct {
	PID       string
	AT        int // Arrival Time
	BT        int // Burst Time
	PR        int // Priority (lower = more urgent)
	Remaining int // Used by SRTF and Round Robin
	Start     int // When it first/last got the CPU (for display)
	CT        int // Completion Time
	TAT       int // Turnaround Time = CT - AT
	WT        int // Waiting Time    = TAT - BT
}

// GanttBlock represents one contiguous segment of the Gantt chart.
type GanttBlock struct {
	PID   string
	Start int
	End   int
}

// ══════════════════════════════════════════════════════════
//  SHARED UTILITIES
// ══════════════════════════════════════════════════════════

// cloneProcs returns a deep copy of the process slice.
func cloneProcs(src []Process) []Process {
	dst := make([]Process, len(src))
	copy(dst, src)
	return dst
}

// center returns s padded with spaces so it's centered in a field of `width`.
func center(s string, width int) string {
	if len(s) >= width {
		return s
	}
	total := width - len(s)
	left := total / 2
	right := total - left
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
}

// printGantt renders a text-based Gantt chart from a list of GanttBlocks.
func printGantt(gantt []GanttBlock) {
	fmt.Println("\n  ── Gantt Chart ──")
	bar, timeline := "  ", "  "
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

// displayResults prints the full results table and Gantt chart.
// hasPriority: include the PR column.
// execOrder  : if true, display in execution order; if false, sort by PID.
func displayResults(procs []Process, gantt []GanttBlock, title string, tq int, hasP bool, execOrder bool) {
	sep := strings.Repeat("═", 72)
	fmt.Println("\n" + sep)
	if tq > 0 {
		fmt.Printf("  %s  (Time Quantum = %d)\n", title, tq)
	} else {
		fmt.Printf("  %s\n", title)
	}
	fmt.Println(sep)

	hdr := fmt.Sprintf("%-6s %-6s %-6s", "PID", "AT", "BT")
	if hasP {
		hdr += fmt.Sprintf(" %-6s", "PR")
	}
	hdr += fmt.Sprintf(" %-6s %-6s %-6s", "CT", "TAT", "WT")
	fmt.Println(hdr)
	fmt.Println(strings.Repeat("─", len(hdr)))

	totalTAT, totalWT := 0, 0

	display := cloneProcs(procs)
	if !execOrder {
		sort.Slice(display, func(i, j int) bool { return display[i].PID < display[j].PID })
	}

	for _, p := range display {
		row := fmt.Sprintf("%-6s %-6d %-6d", p.PID, p.AT, p.BT)
		if hasP {
			row += fmt.Sprintf(" %-6d", p.PR)
		}
		row += fmt.Sprintf(" %-6d %-6d %-6d", p.CT, p.TAT, p.WT)
		fmt.Println(row)
		totalTAT += p.TAT
		totalWT += p.WT
	}

	n := len(procs)
	fmt.Println(strings.Repeat("─", len(hdr)))
	fmt.Printf("\n  Average Turnaround Time : %.2f\n", float64(totalTAT)/float64(n))
	fmt.Printf("  Average Waiting Time    : %.2f\n", float64(totalWT)/float64(n))
	printGantt(gantt)
}

// compressGantt merges consecutive identical PID slots into one GanttBlock.
// Input: slice of (PID, time-unit) pairs from a tick-by-tick simulation.
func compressGantt(raw [][2]string) []GanttBlock {
	// raw[i] = [pid, timeAsString] — we use a helper struct instead.
	// Actually we use []struct{PID string; T int} — see callers.
	return nil // placeholder; actual callers use compressGanttTyped below
}

type tick struct {
	PID string
	T   int
}

func compressGanttTyped(raw []tick) []GanttBlock {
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

// ══════════════════════════════════════════════════════════
//  INPUT HELPERS
// ══════════════════════════════════════════════════════════

// readProcesses reads n processes (with optional priority) from stdin.
func readProcesses(n int, needPriority bool) []Process {
	if needPriority {
		fmt.Println("Enter Arrival Time, Burst Time, and Priority for each process:")
		fmt.Println("(Lower priority number = Higher priority)")
	} else {
		fmt.Println("Enter Arrival Time and Burst Time for each process:")
	}

	procs := make([]Process, n)
	for i := 0; i < n; i++ {
		procs[i].PID = fmt.Sprintf("P%d", i+1)
		fmt.Printf("  %s -> Arrival Time : ", procs[i].PID)
		fmt.Scan(&procs[i].AT)
		fmt.Printf("  %s -> Burst Time  : ", procs[i].PID)
		fmt.Scan(&procs[i].BT)
		if needPriority {
			fmt.Printf("  %s -> Priority    : ", procs[i].PID)
			fmt.Scan(&procs[i].PR)
		}
		procs[i].Remaining = procs[i].BT
	}
	return procs
}

// ══════════════════════════════════════════════════════════
//  ALGORITHM 1: FCFS
// ══════════════════════════════════════════════════════════

// fcfs schedules processes in arrival order (non-preemptive).
func fcfs(original []Process) ([]Process, []GanttBlock) {
	procs := cloneProcs(original)
	sort.SliceStable(procs, func(i, j int) bool {
		if procs[i].AT != procs[j].AT {
			return procs[i].AT < procs[j].AT
		}
		return procs[i].PID < procs[j].PID
	})

	currentTime := 0
	var gantt []GanttBlock

	for i := range procs {
		p := &procs[i]
		if currentTime < p.AT {
			currentTime = p.AT // CPU was idle
		}
		p.Start = currentTime
		p.CT = currentTime + p.BT
		p.TAT = p.CT - p.AT
		p.WT = p.TAT - p.BT
		gantt = append(gantt, GanttBlock{PID: p.PID, Start: p.Start, End: p.CT})
		currentTime = p.CT
	}
	return procs, gantt
}

func runFCFS() {
	fmt.Println("\n┌─────────────────────────────────────────┐")
	fmt.Println("│   FCFS — First Come First Serve         │")
	fmt.Println("└─────────────────────────────────────────┘")
	var n int
	fmt.Print("Enter the number of processes: ")
	fmt.Scan(&n)
	procs := readProcesses(n, false)
	result, gantt := fcfs(procs)
	displayResults(result, gantt, "FCFS SCHEDULING RESULTS", 0, false, true)
}

// ══════════════════════════════════════════════════════════
//  ALGORITHM 2a: SJF Non-Preemptive
// ══════════════════════════════════════════════════════════

// sjfNP picks the shortest available job each time the CPU is free.
func sjfNP(original []Process) ([]Process, []GanttBlock) {
	procs := cloneProcs(original)
	n := len(procs)
	done := make([]bool, n)
	var completed []Process
	var gantt []GanttBlock
	currentTime := 0
	completedCount := 0

	for completedCount < n {
		chosen := -1
		minBT := math.MaxInt32

		for i := 0; i < n; i++ {
			if done[i] || procs[i].AT > currentTime {
				continue
			}
			if procs[i].BT < minBT || (procs[i].BT == minBT && chosen != -1 && procs[i].AT < procs[chosen].AT) {
				minBT = procs[i].BT
				chosen = i
			}
		}

		if chosen == -1 {
			// Idle — jump to nearest arrival.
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

// ══════════════════════════════════════════════════════════
//  ALGORITHM 2b: SRTF (Preemptive SJF)
// ══════════════════════════════════════════════════════════

// srtf simulates tick-by-tick, always running the process
// with the shortest remaining burst time.
func srtf(original []Process) ([]Process, []GanttBlock) {
	procs := cloneProcs(original)
	for i := range procs {
		procs[i].Remaining = procs[i].BT
	}
	n := len(procs)
	currentTime := 0
	completedCount := 0
	var ganttRaw []tick

	for completedCount < n {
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
	return procs, compressGanttTyped(ganttRaw)
}

func runSJF() {
	fmt.Println("\n┌─────────────────────────────────────────┐")
	fmt.Println("│   SJF — Shortest Job First              │")
	fmt.Println("│   (Non-Preemptive + Preemptive/SRTF)   │")
	fmt.Println("└─────────────────────────────────────────┘")
	var n int
	fmt.Print("Enter the number of processes: ")
	fmt.Scan(&n)
	procs := readProcesses(n, false)

	npResult, npGantt := sjfNP(procs)
	displayResults(npResult, npGantt, "SJF NON-PREEMPTIVE RESULTS", 0, false, false)

	pResult, pGantt := srtf(procs)
	displayResults(pResult, pGantt, "SJF PREEMPTIVE (SRTF) RESULTS", 0, false, false)
}

// ══════════════════════════════════════════════════════════
//  ALGORITHM 3: Non-Preemptive Priority
// ══════════════════════════════════════════════════════════

// priorityNP picks the highest-priority (lowest PR number) arrived process.
func priorityNP(original []Process) ([]Process, []GanttBlock) {
	procs := cloneProcs(original)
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

func runPriority() {
	fmt.Println("\n┌─────────────────────────────────────────┐")
	fmt.Println("│   NON-PREEMPTIVE PRIORITY SCHEDULING    │")
	fmt.Println("│   (Lower Number = Higher Priority)      │")
	fmt.Println("└─────────────────────────────────────────┘")
	var n int
	fmt.Print("Enter the number of processes: ")
	fmt.Scan(&n)
	procs := readProcesses(n, true)
	result, gantt := priorityNP(procs)
	displayResults(result, gantt, "PRIORITY SCHEDULING RESULTS", 0, true, true)
}

// ══════════════════════════════════════════════════════════
//  ALGORITHM 4: Round Robin
// ══════════════════════════════════════════════════════════

// roundRobin simulates circular queue CPU scheduling with a fixed time quantum.
func roundRobin(original []Process, tq int) ([]Process, []GanttBlock) {
	procs := cloneProcs(original)
	for i := range procs {
		procs[i].Remaining = procs[i].BT
	}

	// Sort by AT for deterministic queue seeding.
	sort.SliceStable(procs, func(i, j int) bool {
		if procs[i].AT != procs[j].AT {
			return procs[i].AT < procs[j].AT
		}
		return procs[i].PID < procs[j].PID
	})

	n := len(procs)
	ready := []int{} // indices into procs, acting as FIFO queue
	currentTime := 0
	var gantt []GanttBlock
	completedCount := 0
	arrIdx := 0 // next process in sorted order to enter the queue

	// Seed with t=0 arrivals.
	for arrIdx < n && procs[arrIdx].AT <= currentTime {
		ready = append(ready, arrIdx)
		arrIdx++
	}

	for completedCount < n {
		if len(ready) == 0 {
			// CPU idle — jump to next arrival.
			currentTime = procs[arrIdx].AT
			for arrIdx < n && procs[arrIdx].AT <= currentTime {
				ready = append(ready, arrIdx)
				arrIdx++
			}
		}

		// Dequeue front process.
		idx := ready[0]
		ready = ready[1:]

		execTime := tq
		if procs[idx].Remaining < tq {
			execTime = procs[idx].Remaining
		}

		start := currentTime
		currentTime += execTime
		procs[idx].Remaining -= execTime
		gantt = append(gantt, GanttBlock{PID: procs[idx].PID, Start: start, End: currentTime})

		// Enqueue newly arrived processes BEFORE re-queuing preempted one.
		for arrIdx < n && procs[arrIdx].AT <= currentTime {
			ready = append(ready, arrIdx)
			arrIdx++
		}

		if procs[idx].Remaining == 0 {
			procs[idx].CT = currentTime
			procs[idx].TAT = procs[idx].CT - procs[idx].AT
			procs[idx].WT = procs[idx].TAT - procs[idx].BT
			completedCount++
		} else {
			ready = append(ready, idx) // preempted — goes to back
		}
	}
	return procs, gantt
}

func runRoundRobin() {
	fmt.Println("\n┌─────────────────────────────────────────┐")
	fmt.Println("│   ROUND ROBIN SCHEDULING                │")
	fmt.Println("└─────────────────────────────────────────┘")
	var n int
	fmt.Print("Enter the number of processes: ")
	fmt.Scan(&n)
	procs := readProcesses(n, false)
	var tq int
	fmt.Print("Enter Time Quantum: ")
	fmt.Scan(&tq)
	result, gantt := roundRobin(procs, tq)
	displayResults(result, gantt, "ROUND ROBIN SCHEDULING RESULTS", tq, false, false)
}

// ══════════════════════════════════════════════════════════
//  RUN ALL
// ══════════════════════════════════════════════════════════

func runAll() {
	fmt.Println("\n[ALL ALGORITHMS — Enter process data once]")
	var n int
	fmt.Print("Enter the number of processes: ")
	fmt.Scan(&n)
	procs := readProcesses(n, true) // includes priority
	var tq int
	fmt.Print("Enter Time Quantum for Round Robin: ")
	fmt.Scan(&tq)

	// FCFS
	r, g := fcfs(procs)
	displayResults(r, g, "FCFS RESULTS", 0, false, true)

	// SJF Non-Preemptive
	r, g = sjfNP(procs)
	displayResults(r, g, "SJF NON-PREEMPTIVE RESULTS", 0, false, false)

	// SRTF
	r, g = srtf(procs)
	displayResults(r, g, "SJF PREEMPTIVE (SRTF) RESULTS", 0, false, false)

	// Priority
	r, g = priorityNP(procs)
	displayResults(r, g, "PRIORITY SCHEDULING RESULTS", 0, true, true)

	// Round Robin
	r, g = roundRobin(procs, tq)
	displayResults(r, g, "ROUND ROBIN RESULTS", tq, false, false)
}

// ══════════════════════════════════════════════════════════
//  MAIN MENU
// ══════════════════════════════════════════════════════════

func printMenu() {
	fmt.Println(`
╔══════════════════════════════════════════════════╗
║        CPU SCHEDULING ALGORITHMS — MENU         ║
╠══════════════════════════════════════════════════╣
║  1. FCFS   — First Come First Serve             ║
║  2. SJF    — Shortest Job First                 ║
║             (Non-Preemptive + Preemptive/SRTF)  ║
║  3. Priority Scheduling (Non-Preemptive)        ║
║  4. Round Robin                                 ║
║  5. Run ALL algorithms (same input set)         ║
║  6. Exit                                        ║
╚══════════════════════════════════════════════════╝`)
}

func main() {
	for {
		printMenu()
		var choice int
		fmt.Print("Enter your choice (1-6): ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			runFCFS()
		case 2:
			runSJF()
		case 3:
			runPriority()
		case 4:
			runRoundRobin()
		case 5:
			runAll()
		case 6:
			fmt.Println("\nExiting... Goodbye!\n")
			return
		default:
			fmt.Println("Invalid choice. Please enter a number between 1 and 6.")
		}
	}
}
