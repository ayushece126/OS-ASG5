# CPU Scheduling Algorithms — Walkthrough

> All algorithms are run on the **same 4 processes** so results can be compared meaningfully.

---

## Input (Common to All Algorithms)

| Process | Arrival Time (AT) | Burst Time (BT) |
|---------|-------------------|-----------------|
| P1      | 0                 | 5               |
| P2      | 1                 | 3               |
| P3      | 2                 | 8               |
| P4      | 3                 | 1               |

**For Priority Scheduling only**, each process also has a priority:

| Process | AT | BT | Priority (lower = higher urgency) |
|---------|----|----|-----------------------------------|
| P1      | 0  | 5  | 3                                 |
| P2      | 1  | 3  | 1                                 |
| P3      | 2  | 8  | 4                                 |
| P4      | 3  | 1  | 2                                 |

**For Round Robin only:** Time Quantum (TQ) = **2**

---

## Key Formulas (Recap)

```
CT  = Completion Time        (when the process finishes)
TAT = CT - AT                (total time from arrival to finish)
WT  = TAT - BT               (time spent just waiting — not on CPU)
```

---

---

## 1. FCFS — First Come First Serve

### Output

```
============================================================
FCFS SCHEDULING — RESULTS
============================================================
PID    AT     BT     Start    CT     TAT    WT
--------------------------------------------------
P1     0      5      0        5      5      0
P2     1      3      5        8      7      4
P3     2      8      8        16     14     6
P4     3      1      16       17     14     13
--------------------------------------------------
Average Turnaround Time : 10.00
Average Waiting Time    : 5.75

--- Gantt Chart ---
|  P1   | P2  |    P3    | P4 |
0       5     8          16   17
```

### Why Did We Get This?

FCFS is the simplest algorithm: **whoever arrived first runs first, and runs to full completion before anyone else touches the CPU.**

Let's trace through the clock step by step:

**t=0:** P1 is the only process that has arrived (AT=0). It starts immediately.

**t=0 → t=5:** P1 runs for its full burst of 5. No preemption in FCFS.
- P1 CT = 5, TAT = 5-0 = 5, WT = 5-5 = **0** ✓ (arrived and immediately ran, never waited)

**t=5:** P1 is done. Who's in the ready queue? P2 (arrived at t=1), P3 (at t=2), P4 (at t=3) — all three have arrived by now. FCFS picks by **arrival order**, so P2 goes next.

**t=5 → t=8:** P2 runs for 3 units.
- P2 CT = 8, TAT = 8-1 = 7, WT = 7-3 = **4** (waited from t=1 to t=5, which is 4 units)

**t=8 → t=16:** P3 runs for 8 units.
- P3 CT = 16, TAT = 16-2 = 14, WT = 14-8 = **6**

**t=16 → t=17:** P4 runs last despite having a burst of just 1.
- P4 CT = 17, TAT = 17-3 = 14, WT = 14-1 = **13** ← This is the **Convoy Effect** in action.

### The Convoy Effect — Explained

P4 only needed **1 unit of CPU**, but it arrived at t=3 and finished at t=17 — waiting **13 units**. It was stuck behind the 8-unit P3. This is exactly what the convoy effect is: **short jobs get trapped behind long ones**, and there's nothing the scheduler can do because it doesn't look at burst times at all.

---

---

## 2. Non-Preemptive Priority Scheduling

### Output

```
======================================================================
  NON-PREEMPTIVE PRIORITY SCHEDULING — RESULTS
======================================================================
PID    AT     BT     PR     Start    CT     TAT    WT
-------------------------------------------------------
P1     0      5      3      0        5      5      0
P2     1      3      1      5        8      7      4
P4     3      1      2      8        9      6      5
P3     2      8      4      9        17     15     7
-------------------------------------------------------
Average Turnaround Time : 8.25
Average Waiting Time    : 4.00

--- Gantt Chart ---
|  P1   | P2  | P4 |    P3    |
0       5     8    9          17
```

### Why Did We Get This?

The rule: **when CPU is free, pick the arrived process with the lowest priority number (highest urgency).**

**t=0:** Only P1 has arrived. It runs. (No choice here regardless of priority.)

**t=5:** P1 finishes. P2 (PR=1), P3 (PR=4), and P4 (PR=2) have all arrived. The scheduler now gets to choose.
- P2 has priority 1 → **highest urgency** → P2 runs next.

**t=8:** P2 finishes. P3 (PR=4) and P4 (PR=2) are waiting.
- P4 has priority 2 → lower number → P4 runs next.

**t=9:** P4 finishes. Only P3 is left, so it runs.

**t=9 → t=17:** P3 completes.
- P3 CT = 17, TAT = 17-2 = 15, WT = 15-8 = **7**

### Comparing to FCFS

Notice the Gantt charts look similar (P1 still runs first since it's the only one at t=0), but the key difference is **P4 jumps ahead of P3** because of its higher priority. In FCFS, P3 blocked P4 for 8 units. Here, P4 only waits until P2 finishes at t=8, then goes immediately — bringing its WT from 13 (FCFS) down to **5**.

Average WT dropped from **5.75 → 4.00** just by being smarter about ordering.

### Starvation Risk

P3 has the lowest priority (PR=4). If new high-priority processes kept arriving, P3 could theoretically **never run**. That's starvation. The fix is *aging* — gradually increasing a waiting process's priority over time — but it's not implemented in this version.

---

---

## 3. Round Robin (Time Quantum = 2)

### Output

```
=================================================================
  ROUND ROBIN SCHEDULING — RESULTS  (Time Quantum = 2)
=================================================================
PID    AT     BT     CT     TAT    WT
----------------------------------------
P1     0      5      13     13     8
P2     1      3      10     9      6
P3     2      8      17     15     7
P4     3      1      9      6      5
----------------------------------------
Average Turnaround Time : 10.75
Average Waiting Time    : 6.50

--- Gantt Chart ---
| P1 | P2 | P3 | P1 | P4 | P2 | P3 | P1 | P3 | P3 |
0    2    4    6    8    9    10   12   13   15   17
```

### Why Did We Get This?

Round Robin gives each process a **2-unit time slice**, then moves it to the back of the queue. Let's trace the queue and clock together:

**t=0:** Queue = [P1] (only P1 has arrived). P1 runs for 2 units.

**t=2:** P1 has 3 remaining. Queue before re-adding P1: P2 arrived at t=1, P3 at t=2 — both arrived *during* P1's slice, so they're enqueued first. Then P1 re-joins.
Queue = [P2, P3, P1]

**t=2 → t=4:** P2 runs for 2 units. P2 has 1 remaining. P4 arrived at t=3 during this slice.
Queue = [P3, P1, P4, P2] (P4 and newly-arrived enqueued, then P2 re-joined)

**t=4 → t=6:** P3 runs for 2 units. 6 remaining.
Queue = [P1, P4, P2, P3]

**t=6 → t=8:** P1 runs for 2 units. 1 remaining.
Queue = [P4, P2, P3, P1]

**t=8 → t=9:** P4 runs for **1 unit** (only 1 remaining, less than TQ=2). P4 is **done**.
- P4 CT=9, TAT=9-3=6, WT=6-1=**5**
Queue = [P2, P3, P1]

**t=9 → t=10:** P2 runs for 1 unit (1 remaining). P2 is **done**.
- P2 CT=10, TAT=10-1=9, WT=9-3=**6**
Queue = [P3, P1]

**t=10 → t=12:** P3 runs for 2 units. 4 remaining.
Queue = [P1, P3]

**t=12 → t=13:** P1 runs for 1 unit (1 remaining). P1 is **done**.
- P1 CT=13, TAT=13-0=13, WT=13-5=**8**
Queue = [P3]

**t=13 → t=17:** P3 runs its remaining 4 units continuously (no competition left). P3 is **done**.
- P3 CT=17, TAT=17-2=15, WT=15-8=**7**

### The Critical Queue Ordering Rule

When P1 finishes its slice at t=2 and goes back to the queue, **newly arrived processes (P2, P3) are enqueued before P1**. This is standard Round Robin behavior — a preempted process goes to the *very back* of the queue, behind anyone who arrived while it was running. This is what the comment in the code is warning about, and it directly affects results.

### Why RR Has Worse Averages Here

Avg WT = **6.50**, the worst of all algorithms for this input. That's not a surprise — RR's goal isn't to minimize waiting time, it's to maximize **fairness and responsiveness**. Every process gets a turn frequently. No one starves. For interactive systems (like a terminal or GUI), this is exactly the right tradeoff — you'd rather have 4 processes each responding in 2s than have 3 processes waiting 10s while one hogs the CPU.

---

---

## 4. SJF — Shortest Job First (Both Variants)

### 4a. Non-Preemptive SJF

#### Output

```
============================================================
  NON-PREEMPTIVE SJF — RESULTS
============================================================
PID    AT     BT     CT     TAT    WT
----------------------------------------
P1     0      5      5      5      0
P2     1      3      9      8      5
P3     2      8      17     15     7
P4     3      1      6      3      2
----------------------------------------
Average Turnaround Time : 7.75
Average Waiting Time    : 3.50

--- Gantt Chart ---
|  P1   | P4 | P2  |    P3    |
0       5    6     9          17
```

#### Why Did We Get This?

**t=0:** Only P1 has arrived. It runs (no choice).

**t=5:** P1 finishes. The ready queue now has P2 (BT=3), P3 (BT=8), P4 (BT=1). The scheduler picks **shortest burst** → P4 (BT=1) wins.

**t=5 → t=6:** P4 runs for 1 unit. Done.
- P4 CT=6, TAT=6-3=3, WT=3-1=**2**

**t=6:** Ready queue: P2 (BT=3), P3 (BT=8). Shortest → P2.

**t=6 → t=9:** P2 runs for 3 units. Done.
- P2 CT=9, TAT=9-1=8, WT=8-3=**5**

**t=9 → t=17:** P3 runs last (only option).
- P3 CT=17, TAT=17-2=15, WT=15-8=**7**

Compared to FCFS, P4's WT dropped from **13 → 2** just because the scheduler noticed it was the shortest job.

---

### 4b. Preemptive SJF — SRTF (Shortest Remaining Time First)

#### Output

```
============================================================
  PREEMPTIVE SJF (SRTF) — RESULTS
============================================================
PID    AT     BT     CT     TAT    WT
----------------------------------------
P1     0      5      9      9      4
P2     1      3      4      3      0
P3     2      8      17     15     7
P4     3      1      5      2      1
----------------------------------------
Average Turnaround Time : 7.25
Average Waiting Time    : 3.00

--- Gantt Chart ---
| P1 | P2  | P4 |  P1  |    P3    |
0    1     4    5      9          17
```

#### Why Did We Get This?

SRTF checks **every single time unit** and can preempt any running process if someone with a shorter remaining time shows up.

**t=0:** P1 is running (remaining=5). It's the only process.

**t=1:** P2 arrives with BT=3. P1 has remaining=4. **3 < 4**, so P2 preempts P1 immediately.

**t=1 → t=4:** P2 runs for 3 units. P2 is done.
- P2 CT=4, TAT=4-1=**3**, WT=3-3=**0** ← P2 never waited at all!

**t=3 → t=4:** P3 arrived at t=2 (remaining=8) and P4 arrived at t=3 (remaining=1). While P2 was running, their arrivals were noted. At t=4 when P2 finishes, ready queue has: P1 (rem=4), P3 (rem=8), P4 (rem=1).

**t=4:** Shortest remaining = P4 (1 unit). P4 runs.

**t=4 → t=5:** P4 done.
- P4 CT=5, TAT=5-3=2, WT=2-1=**1**

**t=5:** Ready queue: P1 (rem=4), P3 (rem=8). P1 is shorter → P1 resumes.

**t=5 → t=9:** P1 runs its remaining 4 units. Done.
- P1 CT=9, TAT=9-0=9, WT=9-5=**4**

**t=9 → t=17:** P3 runs alone. Done.
- P3 CT=17, TAT=17-2=15, WT=15-8=**7**

#### Why SRTF Has the Best Average WT

SRTF's **Avg WT = 3.00** — the lowest across all algorithms. This is not a coincidence. SRTF is **provably optimal** for minimizing average waiting time. The intuition: by always running the shortest remaining job, you unblock as many other jobs as quickly as possible. Short jobs waiting have a multiplied impact on total wait — getting them out fast is always the right call.

The cost: **more context switches** (4 switches in the Gantt vs 3 in FCFS), and in practice you need to know burst times in advance, which is unrealistic in real OS scheduling.

---

---

## Comparison Summary

| Algorithm         | Avg TAT | Avg WT | Preemptive? | Starvation? |
|-------------------|---------|--------|-------------|-------------|
| FCFS              | 10.00   | 5.75   | No          | No          |
| Priority (NP)     | 8.25    | 4.00   | No          | Yes (low-PR)|
| Round Robin (TQ=2)| 10.75   | 6.50   | Yes         | No          |
| SJF (NP)          | 7.75    | 3.50   | No          | Yes (long BT)|
| SRTF              | 7.25    | 3.00   | Yes         | Yes (long BT)|

