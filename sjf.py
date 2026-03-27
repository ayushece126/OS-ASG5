"""
SJF (Shortest Job First) CPU Scheduling Algorithm
==================================================
TWO VARIANTS:

1. NON-PREEMPTIVE SJF:
   - At each scheduling point (when CPU becomes free), pick the process
     with the smallest Burst Time from all currently arrived processes.
   - Once selected, it runs to completion — no interruption.

2. PREEMPTIVE SJF (also called SRTF — Shortest Remaining Time First):
   - At every time unit, the process with the smallest REMAINING burst time
     runs. If a new process arrives with a shorter remaining time than the
     currently running process, it PREEMPTS (kicks out) the current one.
   - This gives optimal average waiting time among all scheduling algorithms.

KEY TERMS:
    Remaining Time (RT)  : Burst time left for a process (used in SRTF).
    Completion Time (CT) : When the process finishes.
    Turnaround Time (TAT): CT - AT
    Waiting Time (WT)    : TAT - BT
"""


def get_input():
    """Read process data from the user."""
    n = int(input("Enter the number of processes: "))
    processes = []
    print("\nEnter Arrival Time and Burst Time for each process:")
    for i in range(n):
        pid = f"P{i + 1}"
        at = int(input(f"  {pid} -> Arrival Time: "))
        bt = int(input(f"  {pid} -> Burst Time : "))
        processes.append({"pid": pid, "at": at, "bt": bt})
    return processes


# ─────────────────────────────────────────────
# NON-PREEMPTIVE SJF
# ─────────────────────────────────────────────

def sjf_non_preemptive(processes):
    """
    Algorithm:
    1. Sort by arrival time initially.
    2. Maintain a ready queue of arrived-but-not-yet-run processes.
    3. When CPU is free, select process with minimum BT from ready queue.
    4. Run it to completion, update clock.
    """
    import copy
    procs = copy.deepcopy(processes)
    n = len(procs)
    completed = []
    remaining = list(procs)
    current_time = 0
    gantt = []

    while remaining:
        # Filter: processes that have arrived by current_time
        available = [p for p in remaining if p["at"] <= current_time]

        if not available:
            # CPU is idle — jump to the next arriving process
            current_time = min(p["at"] for p in remaining)
            available = [p for p in remaining if p["at"] <= current_time]

        # Pick process with smallest burst time; tie-break by arrival time
        chosen = min(available, key=lambda p: (p["bt"], p["at"]))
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


# ─────────────────────────────────────────────
# PREEMPTIVE SJF (SRTF)
# ─────────────────────────────────────────────

def sjf_preemptive(processes):
    """
    Algorithm (time-unit simulation):
    1. Each unit of time, check all arrived processes.
    2. Pick the one with minimum remaining burst time.
    3. Run it for 1 unit. Decrement its remaining time.
    4. If remaining time hits 0 → process is complete.
    5. Track context switches for Gantt chart (merge consecutive same-PID slots).
    """
    import copy
    procs = copy.deepcopy(processes)
    for p in procs:
        p["remaining"] = p["bt"]
        p["ct"] = 0
        p["started"] = False

    n = len(procs)
    completed_count = 0
    current_time = 0
    gantt_raw = []  # (pid, time_unit)

    # Find simulation end: last arrival + sum of all burst times (worst case)
    max_time = sum(p["bt"] for p in procs) + max(p["at"] for p in procs) + 1

    while completed_count < n:
        # Available: arrived and not yet done
        available = [p for p in procs if p["at"] <= current_time and p["remaining"] > 0]

        if not available:
            gantt_raw.append(("IDLE", current_time))
            current_time += 1
            continue

        # Pick shortest remaining time; tie-break by arrival time
        chosen = min(available, key=lambda p: (p["remaining"], p["at"]))
        gantt_raw.append((chosen["pid"], current_time))

        chosen["remaining"] -= 1
        current_time += 1

        if chosen["remaining"] == 0:
            chosen["ct"] = current_time
            chosen["tat"] = chosen["ct"] - chosen["at"]
            chosen["wt"] = chosen["tat"] - chosen["bt"]
            completed_count += 1

    # Compress gantt_raw into (pid, start, end) blocks
    gantt = compress_gantt(gantt_raw)
    return procs, gantt


def compress_gantt(gantt_raw):
    """Merge consecutive same-PID time slots into a single block."""
    if not gantt_raw:
        return []
    gantt = []
    pid, start = gantt_raw[0]
    for i in range(1, len(gantt_raw)):
        current_pid, t = gantt_raw[i]
        if current_pid != pid:
            gantt.append((pid, start, t))
            pid, start = current_pid, t
    # Close last block
    gantt.append((pid, start, gantt_raw[-1][1] + 1))
    return gantt


# ─────────────────────────────────────────────
# DISPLAY
# ─────────────────────────────────────────────

def display_results(processes, gantt, title):
    """Print the results table and Gantt chart."""
    print("\n" + "=" * 70)
    print(f"  {title}")
    print("=" * 70)

    print(f"{'PID':<6} {'AT':<6} {'BT':<6} {'CT':<6} {'TAT':<6} {'WT':<6}")
    print("-" * 40)

    total_tat = 0
    total_wt = 0
    n = len(processes)

    # Sort by PID for clean display
    for p in sorted(processes, key=lambda x: x["pid"]):
        print(f"{p['pid']:<6} {p['at']:<6} {p['bt']:<6} {p['ct']:<6} {p['tat']:<6} {p['wt']:<6}")
        total_tat += p["tat"]
        total_wt += p["wt"]

    print("-" * 40)
    print(f"\nAverage Turnaround Time : {total_tat / n:.2f}")
    print(f"Average Waiting Time    : {total_wt / n:.2f}")

    # Gantt Chart
    print("\n--- Gantt Chart ---")
    bar = ""
    timeline = ""
    for pid, start, end in gantt:
        width = max(len(pid) + 2, (end - start) + 2)
        bar += f"|{pid:^{width}}"
        timeline += f"{start:<{width}} "
    bar += "|"
    timeline += f"{gantt[-1][2]}"
    print(bar)
    print(timeline)
    print()


def main():
    print("========================================")
    print("   SJF CPU SCHEDULING ALGORITHM")
    print("   (Non-Preemptive + Preemptive/SRTF)")
    print("========================================")

    processes = get_input()

    print("\n--- Running Non-Preemptive SJF ---")
    np_result, np_gantt = sjf_non_preemptive(processes)
    display_results(np_result, np_gantt, "NON-PREEMPTIVE SJF — RESULTS")

    print("\n--- Running Preemptive SJF (SRTF) ---")
    p_result, p_gantt = sjf_preemptive(processes)
    display_results(p_result, p_gantt, "PREEMPTIVE SJF (SRTF) — RESULTS")


if __name__ == "__main__":
    main()
