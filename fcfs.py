"""
FCFS (First Come First Serve) CPU Scheduling Algorithm
=======================================================
CONCEPT:
    Processes are executed in the exact order they arrive.
    It is non-preemptive — once a process starts, it runs to completion.
    Simple but can cause the "convoy effect" (short jobs stuck behind long ones).

KEY TERMS:
    Arrival Time (AT)    : When the process enters the ready queue.
    Burst Time (BT)      : Total CPU time the process needs.
    Completion Time (CT) : When the process finishes execution.
    Turnaround Time (TAT): CT - AT  (total time from arrival to completion)
    Waiting Time (WT)    : TAT - BT (time spent waiting in the ready queue)
"""


def get_input():
    
    n = int(input("Enter the number of processes: "))
    processes = []
    print("\nEnter Arrival Time and Burst Time for each process:")
    for i in range(n):
        pid = f"P{i + 1}"
        at = int(input(f"  {pid} -> Arrival Time: "))
        bt = int(input(f"  {pid} -> Burst Time : "))
        processes.append({"pid": pid, "at": at, "bt": bt})
    return processes


def fcfs_schedule(processes):
    """
    Core FCFS logic.

    Steps:
    1. Sort processes by arrival time (ties broken by process order).
    2. Maintain a 'current_time' clock.
    3. For each process in order:
       - If CPU is idle (current_time < process AT), jump time forward to AT.
       - Start time = current_time
       - CT = current_time + BT
       - TAT = CT - AT
       - WT  = TAT - BT
    """
    # Sort by arrival time; stable sort preserves input order for ties
    processes = sorted(processes, key=lambda p: (p["at"], p["pid"]))

    current_time = 0
    gantt = []  # List of (pid, start, end) for Gantt chart

    for p in processes:
        # If CPU was idle, skip to when this process arrives
        if current_time < p["at"]:
            current_time = p["at"]

        start_time = current_time
        ct = current_time + p["bt"]

        p["start"] = start_time
        p["ct"] = ct
        p["tat"] = ct - p["at"]
        p["wt"] = p["tat"] - p["bt"]

        gantt.append((p["pid"], start_time, ct))
        current_time = ct

    return processes, gantt


def display_results(processes, gantt):
    """Print the results table and Gantt chart."""
    print("\n" + "=" * 70)
    print("FCFS SCHEDULING — RESULTS")
    print("=" * 70)

    # Table header
    print(f"{'PID':<6} {'AT':<6} {'BT':<6} {'Start':<8} {'CT':<6} {'TAT':<6} {'WT':<6}")
    print("-" * 50)

    total_tat = 0
    total_wt = 0

    for p in processes:
        print(f"{p['pid']:<6} {p['at']:<6} {p['bt']:<6} {p['start']:<8} "
              f"{p['ct']:<6} {p['tat']:<6} {p['wt']:<6}")
        total_tat += p["tat"]
        total_wt += p["wt"]

    n = len(processes)
    print("-" * 50)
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
    print("========================================")
    print("   FCFS CPU SCHEDULING ALGORITHM")
    print("========================================")
    processes = get_input()
    scheduled, gantt = fcfs_schedule(processes)
    display_results(scheduled, gantt)


if __name__ == "__main__":
    main()
