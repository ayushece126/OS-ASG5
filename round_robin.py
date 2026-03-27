"""
Round Robin (RR) CPU Scheduling Algorithm
==========================================
CONCEPT:
    Every process gets a fixed slice of CPU time called the TIME QUANTUM (TQ).
    Processes are placed in a circular queue. The CPU cycles through them,
    giving each at most TQ units. If a process isn't done in TQ, it goes back
    to the end of the queue.

    This is PREEMPTIVE and designed for time-sharing systems.
    It provides fairness — no process monopolizes the CPU.

QUEUE MANAGEMENT (critical for correctness):
    When a process finishes its TQ and is re-queued, newly arrived processes
    (that arrived during the last TQ) should be enqueued BEFORE the preempted
    process is added back. This is the standard OS convention.

    This is implemented here using an event-driven simulation that tracks
    exact arrival and re-entry times.

KEY TERMS:
    Time Quantum (TQ)    : Fixed CPU slice per turn.
    Remaining Time (RT)  : Burst time still left for a process.
    Completion Time (CT) : When the process finishes.
    Turnaround Time (TAT): CT - AT
    Waiting Time (WT)    : TAT - BT
"""

from collections import deque


def get_input():
    """Read process data and time quantum from the user."""
    n = int(input("Enter the number of processes: "))
    processes = []
    print("\nEnter Arrival Time and Burst Time for each process:")
    for i in range(n):
        pid = f"P{i + 1}"
        at = int(input(f"  {pid} -> Arrival Time: "))
        bt = int(input(f"  {pid} -> Burst Time : "))
        processes.append({"pid": pid, "at": at, "bt": bt})
    tq = int(input("\nEnter Time Quantum: "))
    return processes, tq


def round_robin(processes, tq):
    """
    Algorithm:
    1. Sort processes by arrival time.
    2. Use a ready queue (deque). Start by enqueuing processes that arrive at t=0.
    3. At each step, dequeue a process, run it for min(TQ, remaining_time).
    4. After running:
       - Enqueue any new arrivals that arrived during this burst (at <= new_time).
       - If process is not done, re-enqueue it AFTER new arrivals.
    5. Repeat until all processes complete.

    This ensures that new arrivals get ahead of preempted processes in the queue,
    which is the standard Round Robin behavior.
    """
    import copy
    procs = copy.deepcopy(processes)
    for p in procs:
        p["remaining"] = p["bt"]
        p["ct"] = 0

    # Sort by arrival time
    procs_sorted = sorted(procs, key=lambda p: (p["at"], p["pid"]))

    ready_queue = deque()
    current_time = 0
    gantt = []
    completed = []
    n = len(procs_sorted)
    completed_count = 0

    # Track which processes have been added to the queue
    in_queue = set()

    # Index pointer for procs_sorted (to know what's arrived)
    arrival_index = 0

    # Enqueue processes arriving at time 0
    while arrival_index < n and procs_sorted[arrival_index]["at"] <= current_time:
        ready_queue.append(procs_sorted[arrival_index])
        in_queue.add(procs_sorted[arrival_index]["pid"])
        arrival_index += 1

    while completed_count < n:
        if not ready_queue:
            # CPU is idle — jump to next arriving process
            current_time = procs_sorted[arrival_index]["at"]
            while arrival_index < n and procs_sorted[arrival_index]["at"] <= current_time:
                ready_queue.append(procs_sorted[arrival_index])
                in_queue.add(procs_sorted[arrival_index]["pid"])
                arrival_index += 1

        current_proc = ready_queue.popleft()

        # Execute for min(TQ, remaining)
        exec_time = min(tq, current_proc["remaining"])
        start_time = current_time
        current_time += exec_time
        current_proc["remaining"] -= exec_time

        gantt.append((current_proc["pid"], start_time, current_time))

        # Enqueue newly arrived processes (arrived during this burst)
        while arrival_index < n and procs_sorted[arrival_index]["at"] <= current_time:
            ready_queue.append(procs_sorted[arrival_index])
            in_queue.add(procs_sorted[arrival_index]["pid"])
            arrival_index += 1

        if current_proc["remaining"] == 0:
            # Process is done
            current_proc["ct"] = current_time
            current_proc["tat"] = current_proc["ct"] - current_proc["at"]
            current_proc["wt"] = current_proc["tat"] - current_proc["bt"]
            completed.append(current_proc)
            completed_count += 1
        else:
            # Not done — put it back at the end of the queue
            ready_queue.append(current_proc)

    return completed, gantt


def display_results(processes, gantt, tq):
    """Print the results table and Gantt chart."""
    print("\n" + "=" * 70)
    print(f"  ROUND ROBIN SCHEDULING — RESULTS  (Time Quantum = {tq})")
    print("=" * 70)

    print(f"{'PID':<6} {'AT':<6} {'BT':<6} {'CT':<6} {'TAT':<6} {'WT':<6}")
    print("-" * 40)

    total_tat = 0
    total_wt = 0

    # Sort by PID for display
    for p in sorted(processes, key=lambda x: x["pid"]):
        print(f"{p['pid']:<6} {p['at']:<6} {p['bt']:<6} {p['ct']:<6} {p['tat']:<6} {p['wt']:<6}")
        total_tat += p["tat"]
        total_wt += p["wt"]

    n = len(processes)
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
    print("   ROUND ROBIN CPU SCHEDULING")
    print("========================================")
    processes, tq = get_input()
    completed, gantt = round_robin(processes, tq)
    display_results(completed, gantt, tq)


if __name__ == "__main__":
    main()
