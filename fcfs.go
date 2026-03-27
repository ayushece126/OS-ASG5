/*
FCFS (First Come First Serve) CPU Scheduling — Go Implementation
================================================================
CONCEPT:
  Processes execute in the order they arrive.
  Non-preemptive: once a process starts, it runs to completion.
  Simple but can cause the "convoy effect" (short jobs stuck behind long ones).

KEY TERMS:
  AT  — Arrival Time   : when the process enters the ready queue
  BT  — Burst Time     : total CPU time the process needs
  CT  — Completion Time: when the process finishes
  TAT — Turnaround Time: CT - AT
  WT  — Waiting Time   : TAT - BT
*/

package main

import (
	"fmt"
	"sort"
	"strings"
)

// Process holds all data for one process.
type Process struct {
	PID   string
	AT    int // Arrival Time
	BT    int // Burst Time
	Start int // When it actually started on CPU
	CT    int // Completion Time
	TAT   int // Turnaround Time
	WT    int // Waiting Time
}

// GanttBlock represents one segment of the Gantt chart.
type GanttBlock struct {
	PID   string
	Start int
	End   int
}

// getInput reads process data from stdin.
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
	}
	return processes
}

// fcfsSchedule applies FCFS and returns the scheduled processes and Gantt chart.
func fcfsSchedule(processes []Process) ([]Process, []GanttBlock) {
	// Sort by arrival time; stable sort preserves input order for ties.
	sort.SliceStable(processes, func(i, j int) bool {
		if processes[i].AT != processes[j].AT {
			return processes[i].AT < processes[j].AT
		}
		return processes[i].PID < processes[j].PID
	})

	currentTime := 0
	var gantt []GanttBlock

	for i := range processes {
		p := &processes[i]

		// If CPU is idle, jump forward to when this process arrives.
		if currentTime < p.AT {
			currentTime = p.AT
		}

		p.Start = currentTime
		p.CT = currentTime + p.BT
		p.TAT = p.CT - p.AT
		p.WT = p.TAT - p.BT

		gantt = append(gantt, GanttBlock{PID: p.PID, Start: p.Start, End: p.CT})
		currentTime = p.CT
	}

	return processes, gantt
}

// displayResults prints the results table and Gantt chart.
func displayResults(processes []Process, gantt []GanttBlock) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("FCFS SCHEDULING — RESULTS")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("%-6s %-6s %-6s %-8s %-6s %-6s %-6s\n",
		"PID", "AT", "BT", "Start", "CT", "TAT", "WT")
	fmt.Println(strings.Repeat("-", 50))

	totalTAT, totalWT := 0, 0
	for _, p := range processes {
		fmt.Printf("%-6s %-6d %-6d %-8d %-6d %-6d %-6d\n",
			p.PID, p.AT, p.BT, p.Start, p.CT, p.TAT, p.WT)
		totalTAT += p.TAT
		totalWT += p.WT
	}

	n := len(processes)
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("\nAverage Turnaround Time : %.2f\n", float64(totalTAT)/float64(n))
	fmt.Printf("Average Waiting Time    : %.2f\n", float64(totalWT)/float64(n))

	// Gantt Chart
	printGantt(gantt)
}

// printGantt renders a text-based Gantt chart.
func printGantt(gantt []GanttBlock) {
	fmt.Println("\n--- Gantt Chart ---")
	bar := ""
	timeline := ""
	for _, g := range gantt {
		duration := g.End - g.Start
		width := duration + 2
		if len(g.PID)+2 > width {
			width = len(g.PID) + 2
		}
		// Center PID in its block
		label := fmt.Sprintf("|%-*s", width, center(g.PID, width))
		bar += label
		startStr := fmt.Sprintf("%-*d", width+1, g.Start)
		timeline += startStr
	}
	bar += "|"
	timeline += fmt.Sprintf("%d", gantt[len(gantt)-1].End)
	fmt.Println(bar)
	fmt.Println(timeline)
	fmt.Println()
}

// center returns s centered in a field of given width (padded with spaces).
func center(s string, width int) string {
	if len(s) >= width {
		return s
	}
	totalPad := width - len(s)
	leftPad := totalPad / 2
	rightPad := totalPad - leftPad
	return strings.Repeat(" ", leftPad) + s + strings.Repeat(" ", rightPad)
}

func main() {
	fmt.Println("========================================")
	fmt.Println("   FCFS CPU SCHEDULING ALGORITHM")
	fmt.Println("========================================")

	processes := getInput()
	scheduled, gantt := fcfsSchedule(processes)
	displayResults(scheduled, gantt)
}
