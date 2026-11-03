# Discrete Mathematics (dr Popieluch): Solutions to the Mock Test

> Worked solutions written by Claude, not by the teacher. Check them against your class notes.
>
> Solutions to [[08__test__mock-test]] (`pdf/Kolokwium próbne (2 wersje) Vistula 2026-27.pdf`).

## Version 1

### Question 1

Let $\varphi = p \to (p \wedge q)$ and $\psi = (\sim p \vee \sim q) \to \sim q$. We check $\varphi \equiv \psi$ for all four valuations:

| $p$ | $q$ | $p \wedge q$ | $\varphi = p \to (p \wedge q)$ | $\sim p$ | $\sim q$ | $\sim p \vee \sim q$ | $\psi = (\sim p \vee \sim q) \to \sim q$ | $\varphi \equiv \psi$ |
|---|---|---|---|---|---|---|---|---|
| 1 | 1 | 1 | 1 | 0 | 0 | 0 | 1 | **1** |
| 1 | 0 | 0 | 0 | 0 | 1 | 1 | 1 | **0** |
| 0 | 1 | 0 | 1 | 1 | 0 | 1 | 0 | **0** |
| 0 | 0 | 0 | 1 | 1 | 1 | 1 | 1 | **1** |

The last column contains $0$ (for $p = 1, q = 0$ and for $p = 0, q = 1$), so **the formula is not a tautology**. (It is satisfiable but not a tautology; it is in fact equivalent to $p \equiv q$.)

### Question 2

The sentence $\exists n \forall m\, (n = m \vee n < m)$, i.e. $\exists n \forall m\, (n \leq m)$, says: **"there is a smallest element"**.

- **(a) In $\mathbb{N}$: true.** Take $n = 0$ (or $n = 1$ if your convention is $\mathbb{N} = \{1, 2, \dots\}$): every natural number $m$ satisfies $n = m$ or $n < m$.
- **(b) In $\mathbb{Z}$: false.** For every integer $n$ take $m = n - 1$: then $n \neq m$ and $n \not< m$. So no $n$ works.

### Question 3

**(i)** For $\leq$ on $\mathbb{Z}$:

- (a) reflexive: **yes**, $n \leq n$.
- (b) irreflexive: **no**, e.g. $0 \leq 0$.
- (c) symmetric: **no**, $0 \leq 1$ but $1 \not\leq 0$.
- (d) transitive: **yes**, $k \leq m$ and $m \leq n$ give $k \leq n$.

(It is also antisymmetric, so $\leq$ is a partial, in fact linear, order.)

**(ii)** Rows and columns indexed by $0, 1, 2, 3, 4$; the entry in row $i$, column $j$ is $1$ iff $i \leq j$:

$$
M_{\leq} =
\begin{pmatrix}
1 & 1 & 1 & 1 & 1 \\
0 & 1 & 1 & 1 & 1 \\
0 & 0 & 1 & 1 & 1 \\
0 & 0 & 0 & 1 & 1 \\
0 & 0 & 0 & 0 & 1
\end{pmatrix}
$$

(an upper triangular matrix of ones; it has $15$ ones, one for each pair $i \leq j$).

### Question 4

A 10-digit number has 10 positions, and the first digit cannot be $0$.

1. Choose the positions of the four zeros among the last 9 positions: $\binom{9}{4} = 126$ ways.
2. The remaining $6$ positions (including the first one) get nonzero digits: $9^6 = 531\,441$ ways.

$$
\boxed{\binom{9}{4} \cdot 9^6 = 126 \cdot 531\,441 = 66\,961\,566}
$$

(Checked by computer with a digit-by-digit count.)

### Question 5

$a_n = 7a_{n-1} - 12a_{n-2}$. The characteristic equation:

$$
r^2 - 7r + 12 = 0 \iff (r - 3)(r - 4) = 0 \iff r \in \{3, 4\}.
$$

So $a_n = A \cdot 3^n + B \cdot 4^n$. From the initial conditions:

$$
\begin{cases} a_0 = A + B = 3 \\ a_1 = 3A + 4B = 13 \end{cases}
\quad\Longrightarrow\quad B = 13 - 3 \cdot 3 = 4,\quad A = -1 .
$$

$$
\boxed{a_n = 4 \cdot 4^n - 3^n = 4^{n+1} - 3^n}
$$

Check: $a_0 = 4 - 1 = 3$, $a_1 = 16 - 3 = 13$, $a_2 = 64 - 9 = 55 = 7 \cdot 13 - 12 \cdot 3$. (The formula agrees with the recurrence for $n = 0, \dots, 7$.)

## Version 2

### Question 1

The word KOMPUTER has 8 letters, all different (K, O, M, P, U, T, E, R). So the number of permutations is

$$
\boxed{8!} \;(= 40\,320).
$$

### Question 2

$a_n = 2a_{n-1} + a_{n-2}$, $a_1 = 0$, $a_2 = 1$:

$$
\begin{aligned}
a_3 &= 2 \cdot 1 + 0 = 2, \\
a_4 &= 2 \cdot 2 + 1 = 5, \\
a_5 &= 2 \cdot 5 + 2 = 12, \\
a_6 &= 2 \cdot 12 + 5 = 29, \\
a_7 &= 2 \cdot 29 + 12 = 70.
\end{aligned}
$$

**Answer:** $a_3, \dots, a_7 = 2, 5, 12, 29, 70$.

### Question 3

1) Every student likes doughnuts:
$$
\forall x\, \big(S(x) \to P(x)\big)
$$

2) Some students do not like doughnuts:
$$
\exists x\, \big(S(x) \wedge \sim P(x)\big)
$$

Typical mistakes: $\forall x\, (S(x) \wedge P(x))$ would say "everybody is a student and likes doughnuts", and $\exists x\, (S(x) \to \sim P(x))$ would already be true if some $x$ is not a student. Note also that sentence 2) is exactly the negation of sentence 1): $\sim \forall x\, (S(x) \to P(x)) \equiv \exists x\, (S(x) \wedge \sim P(x))$.

### Question 4

We must show: for all $y, z \in R[x]$, $(y, z) \in R$ (this includes $y = z$).

**Proof.** Let $y, z \in R[x]$. By the definition of the image, $(x, y) \in R$ and $(x, z) \in R$. Since $R$ is Euclidean, applying its defining condition to $x, y, z$ gives $(y, z) \in R$. As $y, z$ were arbitrary elements of $R[x]$, we get $R[x] \times R[x] \subseteq R$, i.e. $R \cap (R[x] \times R[x]) = R[x] \times R[x]$: the restriction of $R$ to $R[x]$ is universal. (If $R[x] = \emptyset$, the claim is trivially true.) $\blacksquare$

### Question 5

**Answer: the formula $(\alpha_1 \wedge \dots \wedge \alpha_n) \longrightarrow \beta$ is a tautology**, i.e. $\beta$ follows logically from $\alpha_1, \dots, \alpha_n$.

**Justification.** Suppose there were a valuation $v$ with $v\big((\alpha_1 \wedge \dots \wedge \alpha_n) \to \beta\big) = 0$. An implication is false only when its antecedent is true and its consequent false, so $v(\alpha_1) = \dots = v(\alpha_n) = 1$ and $v(\beta) = 0$, i.e. $v(\sim\beta) = 1$. Then $v$ makes all formulas of $\{\alpha_1, \dots, \alpha_n, \sim\beta\}$ true, so this set would be consistent (satisfiable), a contradiction. Hence the implication is true under every valuation.

The assumption that $\{\alpha_1, \dots, \alpha_n\}$ is consistent additionally tells us that the antecedent $\alpha_1 \wedge \dots \wedge \alpha_n$ is satisfiable, so the implication is not true merely "vacuously"; it also shows that $\beta$ is consistent with the $\alpha_i$ (any valuation making all $\alpha_i$ true also makes $\beta$ true).
