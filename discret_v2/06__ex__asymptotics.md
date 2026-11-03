# Discrete Mathematics (dr Popieluch): Exercises 6, Asymptotics

> Translated from `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`, chapter 6 (pages 20 to 21).

> **Notes on this translation.**
> - The lines listing which functions belong to which class (printed in red on the sheet) are the teacher's answers to the classification task; they are kept in place, between the exercises, as on the sheet.
> - The last exercise on the sheet has no number and repeats Exercise 11; it is kept as printed.
> - Worked solutions: [[06__sol__asymptotics]].

## 6. Asymptotics and computational complexity (of algorithms)

### Exercise 1

Show that $1 + 2 + 3 + \dots + n$ belongs to the class $\Theta(n^2)$.

### Classification task

**Let the functions below belong to $\mathbb{R}_{\geq 0}^{\mathbb{N}}$.** Determine the membership of the functions below with respect to the following computational complexity classes: $O(n)$, $o(n)$, $\Theta(n)$, $\Omega(n^2)$, $\omega(n^2)$.

A hint about strategy: perhaps it would be best to first state a thesis (informally) and then prove it by any formal method.

$$
\begin{aligned}
f(n) &= 3^n + n^8 - 17 \\
f(n) &= 2n^3 + n + 1 \\
f(n) &= 5n^2 - 10n + 3 \\
f(n) &= 2\log^2(n) \\
f(n) &= n^2 + n\log(n) \\
f(n) &= 3n - 2 \\
f(n) &= 2^n + 1 \\
f(n) &= n! \\
f(n) &= n\sqrt{n} \\
f(n) &= n^2 \log^3(n) \\
f(n) &= 2024
\end{aligned}
$$

**$\boldsymbol{O(n)}$:** $2\log^2(n),\ 3n - 2,\ 2024$

### Exercise 2

Show that $3n - 2 \in O(n)$ by (i) the method for polynomials (from the definition), (ii) the limit method.

**$\boldsymbol{o(n)}$:** $2\log^2(n),\ 2024$

### Exercise 3

Show that $2024 \in o(n)$ by the limit method, and draw the conclusion that $2024 \in O(n)$.

### Exercise 4

Show that $2\log^2(n) \in o(n)$ by the limit method, and draw the conclusion that $2\log^2(n) \in O(n)$.

**$\boldsymbol{\Theta(n)}$:** $3n - 2$

### Exercise 5

Show that $3n - 2 \in \Omega(n)$ by (i) the method for polynomials (from the definition), (ii) the limit method, and draw the conclusion (based on Exercise 2) that $3n - 2 \in \Theta(n)$.

**$\boldsymbol{\Omega(n^2)}$:** $5n^2 - 10n + 3,\ 2n^3 + n + 1,\ 3^n + n^8 - 17,\ n^2 + n\log(n),\ 2^n + 1,\ n!,\ n^2\log^3(n)$

### Exercise 6

Show that $5n^2 - 10n + 3 \in \Omega(n^2)$ by (i) the method for polynomials (from the definition), (ii) the limit method.

### Exercise 7

Show that $n^2 + n\log(n) \in \Omega(n^2)$ by the limit method.

**$\boldsymbol{\omega(n^2)}$:** $2n^3 + n + 1,\ 3^n + n^8 - 17,\ 2^n + 1,\ n!,\ n^2\log^3(n)$

### Exercise 8

Show that $2n^3 + n + 1 \in \omega(n^2)$ by (i) the method for polynomials (from the definition), (ii) the limit method.

### Exercise 9

Show that $3^n + n^8 - 17 \in \omega(n^2)$ by the limit method.

### Exercise 10

Show that $n^2\log^3(n) \in \omega(n^2)$ by the limit method.

### Exercise 11

Show that $n! \in \omega(2^n)$ by the limit method.

### Exercise (unnumbered)

Show that $n! \in \omega(2^n)$ by the limit method.
