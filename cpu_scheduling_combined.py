"""
CPU Scheduling Algorithms — Combined Script
============================================
All four algorithms in one script with an interactive menu.

Algorithms included:
    1. FCFS   — First Come First Serve (Non-Preemptive)
    2. SJF    — Shortest Job First (Non-Preemptive)
    3. SRTF   — Shortest Remaining Time First (Preemptive SJF)
    4. Priority Scheduling (Non-Preemptive, lower number = higher priority)
    5. Round Robin (Preemptive, user-defined time quantum)

Author: Assignment 5 — OS Lab
"""

from collections import deque
import copy


# ══════════════════════════════════════════════════════════════
#  SHARED UTILITIES
# ══════════════════════════════════════════════════════════════

def get_basic_input(need_priority=False, need_quantum=False):
    """
    Unified input function.
    Returns: (list of process dicts, time_quantum or None)
    """
    n = int(input("Enter the number of processes: "))
    processes = []

    fields = "Arrival Time and Burst Time"
    if need_priority:
        fields += " and Priority"
    print(f"\nEnter {fields} for each process:")
    if need_priority:
        print("(Lower priority number = Higher priority, e.g., 1 is highest)")

    for i in range(n):
        pid = f"P{i + 1}"
        at = int(input(f"  {pid} -> Arrival Time : "))
        bt = int(input(f"  {pid} -> Burst Time  : "))
        p = {"pid": pid, "at": at, "bt": bt}
        if need_priority:
            p["pr"] = int(input(f"  {pid} -> Priority    : "))
        processes.append(p)

    tq = None
    if need_quantum:
        tq = int(input("\nEnter Time Quantum: "))

    return processes, tq


def display_results(processes, gantt, title, tq=None, has_priority=False, execution_order=False):
    """
    Universal display function for all algorithms.

    Args:
        processes       : List of process dicts (with ct, tat, wt fields set).
        gantt           : List of (pid, start, end) tuples.
        title           : Title string for the results block.
        tq              : Time quantum (for RR display only).
        has_priority    : Show priority column if True.
        execution_order : If True, display in execution order (for FCFS, Priority).
    """
    tq_label = f"  (Time Quantum = {tq})" if tq else ""
    print("\n" + "═" * 72)
    print(f"  {title}{tq_label}")
    print("═" * 72)

    # Build header
    col = f"{'PID':<6} {'AT':<6} {'BT':<6}"
    if has_priority:
        col += f" {'PR':<6}"
    col += f" {'CT':<6} {'TAT':<6} {'WT':<6}"
    print(col)
    print("─" * (len(col)))

    total_tat = 0
    total_wt = 0

    # Display order
    if execution_order:
        ordered = processes
    else:
        ordered = sorted(processes, key=lambda p: p["pid"])

    for p in ordered:
        row = f"{p['pid']:<6} {p['at']:<6} {p['bt']:<6}"
        if has_priority:
            row += f" {p['pr']:<6}"
        row += f" {p['ct']:<6} {p['tat']:<6} {p['wt']:<6}"
        print(row)
        total_tat += p["tat"]
        total_wt += p["wt"]

    n = len(processes)
    print("─" * (len(col)))
    print(f"\n  Average Turnaround Time : {total_tat / n:.2f}")
    print(f"  Average Waiting Time    : {total_wt / n:.2f}")

    # Gantt Chart
    print("\n  ── Gantt Chart ──")
    bar = "  "
    timeline = "  "
    for pid, start, end in gantt:
        width = max(len(pid) + 2, (end - start) + 2)
        bar += f"|{pid:^{width}}"
        timeline += f"{start:<{width}} "
    bar += "|"
    timeline += f"{gantt[-1][2]}"
    print(bar)
    print(timeline)
    print()


def compress_gantt(gantt_raw):
    """Merge consecutive identical PID time slots into blocks."""
    if not gantt_raw:
        return []
    gantt = []
    pid, start = gantt_raw[0]
    for i in range(1, len(gantt_raw)):
        cur_pid, t = gantt_raw[i]
        if cur_pid != pid:
            gantt.append((pid, start, t))
            pid, start = cur_pid, t
    gantt.append((pid, start, gantt_raw[-1][1] + 1))
    return gantt


# ══════════════════════════════════════════════════════════════
#  ALGORITHM 1: FCFS — First Come First Serve
# ══════════════════════════════════════════════════════════════

def run_fcfs():
    """
    Processes execute in order of arrival.
    Non-preemptive. Simple but can cause convoy effect.
    """
    print("\n┌─────────────────────────────────────────┐")
    print("│   FCFS — First Come First Serve         │")
    print("└─────────────────────────────────────────┘")
    processes, _ = get_basic_input()
    procs = copy.deepcopy(processes)
    procs.sort(key=lambda p: (p["at"], p["pid"]))

    current_time = 0
    gantt = []

    for p in procs:
        if current_time < p["at"]:
            current_time = p["at"]
        start = current_time
        ct = current_time + p["bt"]
        p["start"] = start
        p["ct"] = ct
        p["tat"] = ct - p["at"]
        p["wt"] = p["tat"] - p["bt"]
        gantt.append((p["pid"], start, ct))
        current_time = ct

    display_results(procs, gantt, "FCFS SCHEDULING RESULTS", execution_order=True)


# ══════════════════════════════════════════════════════════════
#  ALGORITHM 2: SJF — Non-Preemptive
# ══════════════════════════════════════════════════════════════

def run_sjf_non_preemptive(processes):
    """
    When CPU is free, pick the arrived process with minimum burst time.
    Runs to completion.
    """
    procs = copy.deepcopy(processes)
    remaining = list(procs)
    completed = []
    current_time = 0
    gantt = []

    while remaining:
        available = [p for p in remaining if p["at"] <= current_time]
        if not available:
            current_time = min(p["at"] for p in remaining)
            available = [p for p in remaining if p["at"] <= current_time]

        chosen = min(available, key=lambda p: (p["bt"], p["at"]))
        remaining.remove(chosen)

        start = current_time
        ct = current_time + chosen["bt"]
        chosen["start"] = start
        chosen["ct"] = ct
        chosen["tat"] = ct - chosen["at"]
        chosen["wt"] = chosen["tat"] - chosen["bt"]
        gantt.append((chosen["pid"], start, ct))
        current_time = ct
        completed.append(chosen)

    return completed, gantt


# ══════════════════════════════════════════════════════════════
#  ALGORITHM 3: SRTF — Preemptive SJF
# ══════════════════════════════════════════════════════════════

def run_sjf_preemptive(processes):
    """
    At every time unit, pick process with shortest REMAINING time.
    Preempts current process if a shorter one arrives.
    Guarantees minimum average waiting time.
    """
    procs = copy.deepcopy(processes)
    for p in procs:
        p["remaining"] = p["bt"]
        p["ct"] = 0

    n = len(procs)
    completed_count = 0
    current_time = 0
    gantt_raw = []

    while completed_count < n:
        available = [p for p in procs if p["at"] <= current_time and p["remaining"] > 0]
        if not available:
            gantt_raw.append(("IDLE", current_time))
            current_time += 1
            continue

        chosen = min(available, key=lambda p: (p["remaining"], p["at"]))
        gantt_raw.append((chosen["pid"], current_time))
        chosen["remaining"] -= 1
        current_time += 1

        if chosen["remaining"] == 0:
            chosen["ct"] = current_time
            chosen["tat"] = chosen["ct"] - chosen["at"]
            chosen["wt"] = chosen["tat"] - chosen["bt"]
            completed_count += 1

    return procs, compress_gantt(gantt_raw)


def run_sjf():
    """Entry point for SJF menu option — runs both variants."""
    print("\n┌─────────────────────────────────────────┐")
    print("│   SJF — Shortest Job First              │")
    print("│   (Non-Preemptive + Preemptive/SRTF)   │")
    print("└─────────────────────────────────────────┘")
    processes, _ = get_basic_input()

    np_result, np_gantt = run_sjf_non_preemptive(processes)
    display_results(np_result, np_gantt, "SJF NON-PREEMPTIVE RESULTS")

    p_result, p_gantt = run_sjf_preemptive(processes)
    display_results(p_result, p_gantt, "SJF PREEMPTIVE (SRTF) RESULTS")


# ══════════════════════════════════════════════════════════════
#  ALGORITHM 4: Non-Preemptive Priority Scheduling
# ══════════════════════════════════════════════════════════════

def run_priority():
    """
    When CPU is free, pick arrived process with lowest priority number.
    Lower number = higher urgency. Non-preemptive.
    """
    print("\n┌─────────────────────────────────────────┐")
    print("│   NON-PREEMPTIVE PRIORITY SCHEDULING    │")
    print("│   (Lower Number = Higher Priority)      │")
    print("└─────────────────────────────────────────┘")
    processes, _ = get_basic_input(need_priority=True)
    procs = copy.deepcopy(processes)
    remaining = list(procs)
    completed = []
    current_time = 0
    gantt = []

    while remaining:
        available = [p for p in remaining if p["at"] <= current_time]
        if not available:
            current_time = min(p["at"] for p in remaining)
            available = [p for p in remaining if p["at"] <= current_time]

        chosen = min(available, key=lambda p: (p["pr"], p["at"]))
        remaining.remove(chosen)

        start = current_time
        ct = current_time + chosen["bt"]
        chosen["start"] = start
        chosen["ct"] = ct
        chosen["tat"] = ct - chosen["at"]
        chosen["wt"] = chosen["tat"] - chosen["bt"]
        gantt.append((chosen["pid"], start, ct))
        current_time = ct
        completed.append(chosen)

    display_results(completed, gantt, "PRIORITY SCHEDULING RESULTS",
                    has_priority=True, execution_order=True)


# ══════════════════════════════════════════════════════════════
#  ALGORITHM 5: Round Robin
# ══════════════════════════════════════════════════════════════

def run_round_robin():
    """
    Circular queue. Each process gets at most TQ time units per turn.
    New arrivals are enqueued before re-queuing preempted processes.
    Fair time sharing — standard for interactive OS.
    """
    print("\n┌─────────────────────────────────────────┐")
    print("│   ROUND ROBIN SCHEDULING                │")
    print("└─────────────────────────────────────────┘")
    processes, tq = get_basic_input(need_quantum=True)
    procs = copy.deepcopy(processes)
    for p in procs:
        p["remaining"] = p["bt"]

    procs_sorted = sorted(procs, key=lambda p: (p["at"], p["pid"]))
    ready_queue = deque()
    current_time = 0
    gantt = []
    completed = []
    n = len(procs_sorted)
    completed_count = 0
    arrival_index = 0

    # Seed queue with t=0 arrivals
    while arrival_index < n and procs_sorted[arrival_index]["at"] <= current_time:
        ready_queue.append(procs_sorted[arrival_index])
        arrival_index += 1

    while completed_count < n:
        if not ready_queue:
            current_time = procs_sorted[arrival_index]["at"]
            while arrival_index < n and procs_sorted[arrival_index]["at"] <= current_time:
                ready_queue.append(procs_sorted[arrival_index])
                arrival_index += 1

        proc = ready_queue.popleft()
        exec_time = min(tq, proc["remaining"])
        start = current_time
        current_time += exec_time
        proc["remaining"] -= exec_time
        gantt.append((proc["pid"], start, current_time))

        # Enqueue newly arrived processes before re-queuing the preempted one
        while arrival_index < n and procs_sorted[arrival_index]["at"] <= current_time:
            ready_queue.append(procs_sorted[arrival_index])
            arrival_index += 1

        if proc["remaining"] == 0:
            proc["ct"] = current_time
            proc["tat"] = proc["ct"] - proc["at"]
            proc["wt"] = proc["tat"] - proc["bt"]
            completed.append(proc)
            completed_count += 1
        else:
            ready_queue.append(proc)

    display_results(completed, gantt, "ROUND ROBIN SCHEDULING RESULTS", tq=tq)


# ══════════════════════════════════════════════════════════════
#  MAIN MENU
# ══════════════════════════════════════════════════════════════

def main():
    menu = """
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
╚══════════════════════════════════════════════════╝
"""

    while True:
        print(menu)
        choice = input("Enter your choice (1-6): ").strip()

        if choice == "1":
            run_fcfs()

        elif choice == "2":
            run_sjf()

        elif choice == "3":
            run_priority()

        elif choice == "4":
            run_round_robin()

        elif choice == "5":
            # Run all algorithms on one input (no priority, ask for quantum)
            print("\n[ALL ALGORITHMS — Enter process data once]")
            n = int(input("Enter the number of processes: "))
            processes = []
            print("Enter Arrival Time, Burst Time, and Priority for each process:")
            for i in range(n):
                pid = f"P{i + 1}"
                at = int(input(f"  {pid} -> Arrival Time : "))
                bt = int(input(f"  {pid} -> Burst Time  : "))
                pr = int(input(f"  {pid} -> Priority    : "))
                processes.append({"pid": pid, "at": at, "bt": bt, "pr": pr})
            tq = int(input("Enter Time Quantum for Round Robin: "))

            # --- FCFS ---
            procs_fcfs = copy.deepcopy(processes)
            procs_fcfs.sort(key=lambda p: (p["at"], p["pid"]))
            current_time = 0
            gantt_fcfs = []
            for p in procs_fcfs:
                if current_time < p["at"]:
                    current_time = p["at"]
                s = current_time
                ct = current_time + p["bt"]
                p["start"] = s; p["ct"] = ct
                p["tat"] = ct - p["at"]; p["wt"] = p["tat"] - p["bt"]
                gantt_fcfs.append((p["pid"], s, ct))
                current_time = ct
            display_results(procs_fcfs, gantt_fcfs, "FCFS RESULTS", execution_order=True)

            # --- SJF Non-Preemptive ---
            sjf_np_res, sjf_np_gantt = run_sjf_non_preemptive(processes)
            display_results(sjf_np_res, sjf_np_gantt, "SJF NON-PREEMPTIVE RESULTS")

            # --- SRTF ---
            sjf_p_res, sjf_p_gantt = run_sjf_preemptive(processes)
            display_results(sjf_p_res, sjf_p_gantt, "SJF PREEMPTIVE (SRTF) RESULTS")

            # --- Priority ---
            procs_pr = copy.deepcopy(processes)
            remaining = list(procs_pr)
            completed_pr = []
            current_time = 0
            gantt_pr = []
            while remaining:
                avail = [p for p in remaining if p["at"] <= current_time]
                if not avail:
                    current_time = min(p["at"] for p in remaining)
                    avail = [p for p in remaining if p["at"] <= current_time]
                chosen = min(avail, key=lambda p: (p["pr"], p["at"]))
                remaining.remove(chosen)
                s = current_time; ct = current_time + chosen["bt"]
                chosen["start"] = s; chosen["ct"] = ct
                chosen["tat"] = ct - chosen["at"]; chosen["wt"] = chosen["tat"] - chosen["bt"]
                gantt_pr.append((chosen["pid"], s, ct))
                current_time = ct; completed_pr.append(chosen)
            display_results(completed_pr, gantt_pr, "PRIORITY SCHEDULING RESULTS",
                            has_priority=True, execution_order=True)

            # --- Round Robin ---
            procs_rr = copy.deepcopy(processes)
            for p in procs_rr:
                p["remaining"] = p["bt"]
            procs_sorted = sorted(procs_rr, key=lambda p: (p["at"], p["pid"]))
            ready_queue = deque()
            current_time = 0; gantt_rr = []; completed_rr = []
            n_rr = len(procs_sorted); completed_count = 0; arrival_index = 0
            while arrival_index < n_rr and procs_sorted[arrival_index]["at"] <= current_time:
                ready_queue.append(procs_sorted[arrival_index]); arrival_index += 1
            while completed_count < n_rr:
                if not ready_queue:
                    current_time = procs_sorted[arrival_index]["at"]
                    while arrival_index < n_rr and procs_sorted[arrival_index]["at"] <= current_time:
                        ready_queue.append(procs_sorted[arrival_index]); arrival_index += 1
                proc = ready_queue.popleft()
                exec_time = min(tq, proc["remaining"])
                s = current_time; current_time += exec_time; proc["remaining"] -= exec_time
                gantt_rr.append((proc["pid"], s, current_time))
                while arrival_index < n_rr and procs_sorted[arrival_index]["at"] <= current_time:
                    ready_queue.append(procs_sorted[arrival_index]); arrival_index += 1
                if proc["remaining"] == 0:
                    proc["ct"] = current_time; proc["tat"] = proc["ct"] - proc["at"]
                    proc["wt"] = proc["tat"] - proc["bt"]
                    completed_rr.append(proc); completed_count += 1
                else:
                    ready_queue.append(proc)
            display_results(completed_rr, gantt_rr, "ROUND ROBIN RESULTS", tq=tq)

        elif choice == "6":
            print("\nExiting... Goodbye!\n")
            break

        else:
            print("Invalid choice. Please enter a number between 1 and 6.")


if __name__ == "__main__":
    main()
