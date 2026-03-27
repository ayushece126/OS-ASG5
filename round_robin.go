/*
Round Robin (RR) CPU Scheduling — Go Implementation
=====================================================
CONCEPT:
  Each process gets at most TQ (Time Quantum) units of CPU per turn.
  Processes cycle through a ready queue. If a process doesn't finish
  within TQ, it goes back to the end of the queue.

  This is PREEMPTIVE — designed for time-sharing / interactive systems.
  Fairness guarantee: no process waits indefinitely.

CRITICAL QUEUE ORDERING RULE:
  When a process is preempted after using its full TQ:
    1. First enqueue any processes that arrived DURING this burst.
    2. Then re-enqueue the preempted process at the back.
  This matches standard OS Round Robin behavior and affects results.

IMPLEMENTATION:
  We use a slice as a FIFO queue (front = index 0, dequeue from front,
  enqueue to back). Go doesn't have a built-in deque, so we use a
  slice with an index pointer for efficiency.

KEY TERMS:
  TQ        — Time Quantum (fixed CPU slice per turn)
  Remaining — Burst time still left for a process
  CT        — Completion Time
  TAT       — CT - AT
  WT        — TAT - BT
*/

package main

import (
	"fmt"
	"sort"
	"strings"
)

// Process holds scheduling data for one process.
type Process struct {
	PID       string
	AT        int
	BT        int
	Remaining int
	CT        int
	TAT       int
	WT        int
}

// GanttBlock is one Gantt chart segment.
type GanttBlock struct {
	PID   string
	Start int
	End   int
}

// getInput reads process data and time quantum.
func getInput() ([]Process, int) {
	var n int
	fmt.Print("Enter the number of processes: ")
	fmt.Scan(&n)

	fmt.Println("\nEnter Arrival Time and Burst Time for each process:")
	processes := make([]Process, n)
	for i := 0; i < n; i++ {
		processes[i].PID = fmt.Sprintf("P%d", i+1)
		fmt.Printf("  %s -> Arrival Time: ", processes[i].PID)
		fmt.Scan(&processes[i].AT)
		fmt.Printf("  %s -> Burst Time : ", processes[i].PID)
		fmt.Scan(&processes[i].BT)
		processes[i].Remaining = processes[i].BT
	}

	var tq int
	fmt.Print("\nEnter Time Quantum: ")
	fmt.Scan(&tq)

	return processes, tq
}

// roundRobin runs the Round Robin scheduling simulation.
//
// Algorithm:
//  1. Sort processes by AT.
//  2. Seed the ready queue with t=0 arrivals.
//  3. Each iteration: dequeue front process, run it for min(TQ, remaining).
//  4. After running:
//     a. Enqueue newly arrived processes (AT <= new currentTime).
//     b. If process not done, re-enqueue it AFTER new arrivals.
//  5. Repeat until all processes finish.
func roundRobin(original []Process, tq int) ([]Process, []GanttBlock) {
	procs := make([]Process, len(original))
	copy(procs, original)

	// Sort by arrival time for deterministic queue seeding.
	sort.SliceStable(procs, func(i, j int) bool {
		if procs[i].AT != procs[j].AT {
			return procs[i].AT < procs[j].AT
		}
		return procs[i].PID < procs[j].PID
	})

	n := len(procs)

	// ready is a queue of pointers into procs slice.
	// We use indices into procs to avoid value-copy issues.
	ready := []int{} // holds indices of procs in queue order
	currentTime := 0
	var gantt []GanttBlock
	completedCount := 0
	arrivalIdx := 0 // next process in sorted order yet to enter queue

	// Seed with processes arriving at t=0.
	for arrivalIdx < n && procs[arrivalIdx].AT <= currentTime {
		ready = append(ready, arrivalIdx)
		arrivalIdx++
	}

	for completedCount < n {
		if len(ready) == 0 {
			// CPU idle — jump to next arrival.
			currentTime = procs[arrivalIdx].AT
			for arrivalIdx < n && procs[arrivalIdx].AT <= currentTime {
				ready = append(ready, arrivalIdx)
				arrivalIdx++
			}
		}

		// Dequeue front.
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
		for arrivalIdx < n && procs[arrivalIdx].AT <= currentTime {
			ready = append(ready, arrivalIdx)
			arrivalIdx++
		}

		if procs[idx].Remaining == 0 {
			// Process done.
			procs[idx].CT = currentTime
			procs[idx].TAT = procs[idx].CT - procs[idx].AT
			procs[idx].WT = procs[idx].TAT - procs[idx].BT
			completedCount++
		} else {
			// Not done — put back at end of queue.
			ready = append(ready, idx)
		}
	}

	return procs, gantt
}

// displayResults prints the table and Gantt chart.
func displayResults(processes []Process, gantt []GanttBlock, tq int) {
	fmt.Println("\n" + strings.Repeat("=", 65))
	fmt.Printf("  ROUND ROBIN SCHEDULING — RESULTS  (Time Quantum = %d)\n", tq)
	fmt.Println(strings.Repeat("=", 65))
	fmt.Printf("%-6s %-6s %-6s %-6s %-6s %-6s\n", "PID", "AT", "BT", "CT", "TAT", "WT")
	fmt.Println(strings.Repeat("-", 40))

	totalTAT, totalWT := 0, 0

	// Sort by PID for clean display.
	sorted := make([]Process, len(processes))
	copy(sorted, processes)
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

func main() {
	fmt.Println("========================================")
	fmt.Println("   ROUND ROBIN CPU SCHEDULING")
	fmt.Println("========================================")

	processes, tq := getInput()
	completed, gantt := roundRobin(processes, tq)
	displayResults(completed, gantt, tq)
}
