"""
Non-Preemptive Priority Scheduling Algorithm
=============================================
CONCEPT:
    Each process is assigned a priority number.
    Convention used here: LOWER number = HIGHER priority (common OS convention).
    (e.g., Priority 1 runs before Priority 5)

    When the CPU becomes free, it selects the highest-priority process
    from all currently arrived (ready) processes.
    Once a process starts, it runs to completion (non-preemptive).

IMPORTANT NOTES:
    - Starvation can occur: low-priority processes may never execute
      if high-priority ones keep arriving. Solution is "aging" (not implemented
      here, as the assignment only asks for basic priority scheduling).
    - Ties in priority are broken by arrival time (earlier arrival wins).

KEY TERMS:
    Priority (PR)        : Scheduling weight — lower number = higher urgency.
    Arrival Time (AT)    : When process enters ready queue.
    Burst Time (BT)      : Total CPU time needed.
    Completion Time (CT) : When process finishes.
    Turnaround Time (TAT): CT - AT
    Waiting Time (WT)    : TAT - BT
"""


def get_input():
    """Read process data including priority from the user."""
    n = int(input("Enter the number of processes: "))
    processes = []
    print("\nEnter Arrival Time, Burst Time, and Priority for each process:")
    print("(Lower priority number = Higher priority, e.g., 1 is highest)")
    for i in range(n):
        pid = f"P{i + 1}"
        at = int(input(f"  {pid} -> Arrival Time : "))
        bt = int(input(f"  {pid} -> Burst Time  : "))
        pr = int(input(f"  {pid} -> Priority    : "))
        processes.append({"pid": pid, "at": at, "bt": bt, "pr": pr})
    return processes


def priority_non_preemptive(processes):
    """
    Algorithm:
    1. Sort by arrival time.
    2. When CPU is free, collect all arrived processes into ready queue.
    3. From ready queue, pick the one with the LOWEST priority number.
       Tie → pick by arrival time (FCFS among equals).
    4. Run it to completion. Update current_time.
    5. Repeat until all processes are done.
    """
    import copy
    procs = copy.deepcopy(processes)
    remaining = list(procs)
    completed = []
    current_time = 0
    gantt = []

    while remaining:
        # All processes that have arrived by now
        available = [p for p in remaining if p["at"] <= current_time]

        if not available:
            # CPU idle — jump to earliest arriving process
            current_time = min(p["at"] for p in remaining)
            available = [p for p in remaining if p["at"] <= current_time]

        # Select: lowest priority number wins. Tie → earliest arrival.
        chosen = min(available, key=lambda p: (p["pr"], p["at"]))
        remaining.remove(chosen)

        start_time = current_time
        ct = current_time + chosen["bt"]

        chosen["start"] = start_time
        chosen["ct"] = ct
        chosen["tat"] = ct - chosen["at"]
        chosen["wt"] = chosen["tat"] - chosen["bt"]

        gantt.append((chosen["pid"], start_time, ct))
        current_time = ct
        completed.append(chosen)

    return completed, gantt


def display_results(processes, gantt):
    """Print the results table and Gantt chart."""
    print("\n" + "=" * 75)
    print("  NON-PREEMPTIVE PRIORITY SCHEDULING — RESULTS")
    print("=" * 75)

    print(f"{'PID':<6} {'AT':<6} {'BT':<6} {'PR':<6} {'Start':<8} {'CT':<6} {'TAT':<6} {'WT':<6}")
    print("-" * 55)

    total_tat = 0
    total_wt = 0

    for p in processes:  # already in execution order
        print(f"{p['pid']:<6} {p['at']:<6} {p['bt']:<6} {p['pr']:<6} "
              f"{p['start']:<8} {p['ct']:<6} {p['tat']:<6} {p['wt']:<6}")
        total_tat += p["tat"]
        total_wt += p["wt"]

    n = len(processes)
    print("-" * 55)
    print(f"\nAverage Turnaround Time : {total_tat / n:.2f}")
    print(f"Average Waiting Time    : {total_wt / n:.2f}")

    # Gantt Chart
    print("\n--- Gantt Chart ---")
    bar = ""
    timeline = ""
    for pid, start, end in gantt:
        width = max(len(pid) + 2, end - start + 2)
        bar += f"|{pid:^{width}}"
        timeline += f"{start:<{width}} "
    bar += "|"
    timeline += f"{gantt[-1][2]}"
    print(bar)
    print(timeline)
    print()


def main():
    print("================================================")
    print("   NON-PREEMPTIVE PRIORITY SCHEDULING")
    print("   (Lower Priority Number = Higher Urgency)")
    print("================================================")
    processes = get_input()
    scheduled, gantt = priority_non_preemptive(processes)
    display_results(scheduled, gantt)


if __name__ == "__main__":
    main()
