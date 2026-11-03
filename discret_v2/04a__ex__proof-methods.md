# Discrete Mathematics (dr Popieluch): Exercises 4a, Proof Methods

> Translated from `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`, chapter 4 "Proof methods" (pages 7 to 8).

> **Notes on the original layout:**
> - The sheet numbers both this chapter and the next one (combinatorics) as "4."; here they are split into `04a` (proof methods) and `04b` (combinatorics).
> - Item f) of part 2 is printed in red in the original (the teacher's emphasis); it is shown in **bold**.
> - The coin puzzle has no letter in the original (it sits between g) and i), so it is item h)); the sheet also has two items labelled l) (the second one would be m)). The original labels are kept.
> - Worked solutions: `04a__sol__proof-methods.md`.

## 4. Proof methods

- The direct method
- Indirect methods: contraposition, reduction to a contradiction (*reductio ad absurdum*)
- Mathematical induction (exercises from the notebook)

## 1. Prove the following theorems by mathematical induction

a) Exercises from the notebook.

b) A number of the form $n^3 - n$ is divisible by $3$, for all $n \in \mathbb{N}$.
   (Hint written next to it: $n(n^2 - 1) = n(n-1)(n+1) = (n-1)n(n+1)$.)

c) A number of the form $7^n - 1$ is divisible by $6$, for all $n \in \mathbb{N}$.

d) A number of the form $2^{2n} - 1$ is divisible by $3$, for all $n \in \mathbb{N}$.

e) A number of the form $3^n + 7^n$ is divisible by $10$, for all *odd* $n \in \mathbb{N}$.

f) The number of all subsets of an $n$-element set is $2^n$.

g) Having coins with denominations of 2 grosz and 5 grosz, one can form any sum of $n$ grosz, for $n \geq 4$.

*(h)* We have a collection of $3^n$ identical gold coins, except for one counterfeit (lighter) coin made of lead and painted gold. We also have a balance scale. Show that the counterfeit coin can be found by making $n$ weighings.

i) $\displaystyle\sum_{k=1}^{n} (2k - 1) = n^2$. A similar example: $2 + 6 + 10 + \cdots + (4n - 2) = 2n^2$.

j) $\displaystyle\sum_{k=1}^{n} k \cdot k! = (n + 1)! - 1$

k) $2^n > 2n$ for all $n > 2$.

l) $2^n < n!$ for all $n > 3$.

l) $3^n > 2n + 1$ for all $n > 1$.

n) The smallest number of moves required to move a *Tower of Hanoi* made of $n$ disks is $2^n - 1$.

o) $\displaystyle\sum_{k=1}^{n} (8k - 5) = 4n^2 - n$

p) $\displaystyle\prod_{k=2}^{n} \left(1 - \frac{1}{k}\right) = \frac{1}{n}$

r) $\displaystyle\prod_{k=2}^{n} \left(1 - \frac{1}{k^2}\right) = \frac{n+1}{2n}$

## 2. Prove by any method

a) $\displaystyle\binom{n}{2} = \frac{n(n-1)}{2}$

b) $\displaystyle\sum_{k=0}^{n} \binom{n}{k} = 2^n$

c) If $3n + 2$ is an even number, then $n$ is also an even number, for all $n \in \mathbb{Z}$.

d) For all $n \in \mathbb{N}$, a number of the form $n^2 + 3n + 2$ is not a prime number.

e) $\displaystyle\binom{n}{k} = \binom{n-1}{k} + \binom{n-1}{k-1}$

f) **Prove $A \setminus B = A \setminus (A \cap B)$ for arbitrary sets $A$ and $B$.**

g) Prove $(A \cap B) \cup (A \cap B^c) = A$ for arbitrary sets $A$ and $B$.

h) Prove De Morgan's laws for sets: $(A \cup B)^c = A^c \cap B^c$ and $(A \cap B)^c = A^c \cup B^c$.
