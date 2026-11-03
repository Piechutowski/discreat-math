# Discrete Mathematics (dr Popieluch): Solutions 1, Propositional Logic

> Worked solutions written by Claude, not by the teacher. Check them against your class notes.
> They solve the exercises in `01__ex__propositional-logic.md` (source: `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`, pages 1 to 2).

**Conventions used below.** $1$ means true, $0$ means false. A set of formulas is *consistent* when some valuation makes all of them true at once. For a pair $\alpha, \beta$:

- *equivalent*: same value in every row;
- *contradictory*: opposite values in every row ($\alpha \equiv \sim\beta$ is a tautology);
- *contraries*: never both true, but both can be false;
- *$\alpha$ implies $\beta$*: every row where $\alpha = 1$ also has $\beta = 1$.

## Exercise 0

There are $9$ strings $s = s_1 s_2$ with $s_1, s_2 \in \{0, 1, 2\}$.

**(1)** $(a \vee b) \wedge (c \vee d)$: the first symbol is $0$ or $1$, and the second symbol is $1$ or $2$.

$$
\boxed{A_1 = \{01,\ 02,\ 11,\ 12\}}
$$

**(2)** $\sim(a \vee b) \wedge (c \vee d)$: the first symbol is neither $0$ nor $1$, so it is $2$; the second symbol is $1$ or $2$.

$$
\boxed{A_2 = \{21,\ 22\}}
$$

**(3)** $(\sim a \vee b) \wedge (c \vee \sim d)$. Since $b$ ("first symbol is $1$") already implies $\sim a$, the disjunction $\sim a \vee b$ simply says "the first symbol is not $0$", so $s_1 \in \{1, 2\}$. Similarly $c$ implies $\sim d$, so $c \vee \sim d$ says "the second symbol is not $2$", so $s_2 \in \{0, 1\}$.

$$
\boxed{A_3 = \{10,\ 11,\ 20,\ 21\}}
$$

## Exercise 1

| Formula | Valuation | Computation | Value |
|---|---|---|---|
| $(p \vee q) \longrightarrow (p \wedge q)$ | $p = 1, q = 0$ | $1 \longrightarrow 0$ | $\mathbf{0}$ |
| $((p \vee q) \wedge \sim p) \longrightarrow \sim q$ | $p = q = 1$ | $(1 \wedge 0) \longrightarrow 0 = 0 \longrightarrow 0$ | $\mathbf{1}$ |
| $(p \vee q) \longrightarrow \sim(p \wedge q)$ | $p = q = 0$ | $0 \longrightarrow \sim 0 = 0 \longrightarrow 1$ | $\mathbf{1}$ |
| $(p \longrightarrow q) \equiv (\sim q \longrightarrow \sim p)$ | $p = 0, q = 1$ | $(0 \longrightarrow 1) \equiv (0 \longrightarrow 1) = 1 \equiv 1$ | $\mathbf{1}$ |

## Exercise 2

**1.** $(p \vee q) \longrightarrow p$

| $p$ | $q$ | $p \vee q$ | $(p \vee q) \longrightarrow p$ |
|---|---|---|---|
| 1 | 1 | 1 | 1 |
| 1 | 0 | 1 | 1 |
| 0 | 1 | 1 | **0** |
| 0 | 0 | 0 | 1 |

**Satisfiable, not a tautology** (false only for $p = 0, q = 1$).

**2.** $p \longrightarrow (p \wedge q)$

| $p$ | $q$ | $p \wedge q$ | $p \longrightarrow (p \wedge q)$ |
|---|---|---|---|
| 1 | 1 | 1 | 1 |
| 1 | 0 | 0 | **0** |
| 0 | 1 | 0 | 1 |
| 0 | 0 | 0 | 1 |

**Satisfiable, not a tautology** (false only for $p = 1, q = 0$).

**3.** $(p \longrightarrow (p \wedge q)) \longrightarrow (\sim p \vee (p \wedge q))$. Write $A = p \longrightarrow (p \wedge q)$ and $B = \sim p \vee (p \wedge q)$.

| $p$ | $q$ | $p \wedge q$ | $A$ | $\sim p$ | $B$ | $A \longrightarrow B$ |
|---|---|---|---|---|---|---|
| 1 | 1 | 1 | 1 | 0 | 1 | 1 |
| 1 | 0 | 0 | 0 | 0 | 0 | 1 |
| 0 | 1 | 0 | 1 | 1 | 1 | 1 |
| 0 | 0 | 0 | 1 | 1 | 1 | 1 |

**Tautology.** (This is no accident: $x \longrightarrow y$ is equivalent to $\sim x \vee y$, so $A$ and $B$ are the same formula in two notations, and $A \longrightarrow A$ is always true.)

**4.** $((p \longrightarrow p) \longrightarrow p) \equiv \sim p$

| $p$ | $p \longrightarrow p$ | $(p \longrightarrow p) \longrightarrow p$ | $\sim p$ | whole formula |
|---|---|---|---|---|
| 1 | 1 | 1 | 0 | **0** |
| 0 | 1 | 0 | 1 | **0** |

**Contradiction** (in particular not satisfiable). The left side simplifies to $p$, and $p \equiv \sim p$ is never true.

**5.** $(((p \longrightarrow r) \wedge (q \longrightarrow r)) \wedge (p \vee q)) \longrightarrow r$. Let $X = (p \longrightarrow r) \wedge (q \longrightarrow r) \wedge (p \vee q)$.

| $p$ | $q$ | $r$ | $p \longrightarrow r$ | $q \longrightarrow r$ | $p \vee q$ | $X$ | $X \longrightarrow r$ |
|---|---|---|---|---|---|---|---|
| 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| 1 | 1 | 0 | 0 | 0 | 1 | 0 | 1 |
| 1 | 0 | 1 | 1 | 1 | 1 | 1 | 1 |
| 1 | 0 | 0 | 0 | 1 | 1 | 0 | 1 |
| 0 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| 0 | 1 | 0 | 1 | 0 | 1 | 0 | 1 |
| 0 | 0 | 1 | 1 | 1 | 0 | 0 | 1 |
| 0 | 0 | 0 | 1 | 1 | 0 | 0 | 1 |

**Tautology** (the law of "proof by cases", constructive dilemma).

**Summary:** 1 and 2 satisfiable (not tautologies), 3 and 5 tautologies, 4 a contradiction.

## Exercise 3

**Pair 1.** $\alpha: p \longrightarrow q$, $\beta: \sim q \longrightarrow \sim p$

| $p$ | $q$ | $\alpha$ | $\sim q$ | $\sim p$ | $\beta$ |
|---|---|---|---|---|---|
| 1 | 1 | 1 | 0 | 0 | 1 |
| 1 | 0 | 0 | 1 | 0 | 0 |
| 0 | 1 | 1 | 0 | 1 | 1 |
| 0 | 0 | 1 | 1 | 1 | 1 |

**Equivalent** (the law of contraposition).

**Pair 2.** $\alpha: \sim(p \longrightarrow (p \wedge q))$, $\beta: p \wedge (\sim p \vee \sim q)$

| $p$ | $q$ | $p \longrightarrow (p \wedge q)$ | $\alpha$ | $\sim p \vee \sim q$ | $\beta$ |
|---|---|---|---|---|---|
| 1 | 1 | 1 | 0 | 0 | 0 |
| 1 | 0 | 0 | 1 | 1 | 1 |
| 0 | 1 | 1 | 0 | 1 | 0 |
| 0 | 0 | 1 | 0 | 1 | 0 |

**Equivalent** (both are just $p \wedge \sim q$).

**Pair 3.** $\alpha: p \wedge q$, $\beta: \sim p \vee \sim q$

| $p$ | $q$ | $\alpha$ | $\beta$ |
|---|---|---|---|
| 1 | 1 | 1 | 0 |
| 1 | 0 | 0 | 1 |
| 0 | 1 | 0 | 1 |
| 0 | 0 | 0 | 1 |

**Contradictory** (opposite values in every row; by De Morgan, $\beta \equiv \sim\alpha$).

**Pair 4.** $\alpha: p \wedge q$, $\beta: p \vee q$

| $p$ | $q$ | $\alpha$ | $\beta$ |
|---|---|---|---|
| 1 | 1 | 1 | 1 |
| 1 | 0 | 0 | 1 |
| 0 | 1 | 0 | 1 |
| 0 | 0 | 0 | 0 |

**$\alpha$ logically implies $\beta$**, but not the other way round (rows 2 and 3).

**Pair 5.** $\alpha: p \wedge (p \longrightarrow q)$, $\beta: p \wedge \sim q$

| $p$ | $q$ | $p \longrightarrow q$ | $\alpha$ | $\beta$ |
|---|---|---|---|---|
| 1 | 1 | 1 | 1 | 0 |
| 1 | 0 | 0 | 0 | 1 |
| 0 | 1 | 1 | 0 | 0 |
| 0 | 0 | 1 | 0 | 0 |

They are never both true, but both are false in rows 3 and 4: **contraries**.

## Exercise 4

**(i) True.** Take any valuation $v$. Since $\alpha$ is a tautology, $v(\alpha) = 1$; since $\alpha \longrightarrow \beta$ is a tautology, $v(\alpha \longrightarrow \beta) = 1$. An implication with a true antecedent is true only if the consequent is true, so $v(\beta) = 1$. As $v$ was arbitrary, $\beta$ is a tautology (modus ponens).

**(ii) False.** Counterexample: $\alpha = p$, $\beta = q \wedge \sim q$. Then $\alpha$ is satisfiable, $\alpha \longrightarrow \beta$ is equivalent to $\sim p$ and is satisfiable (take $p = 0$), but $\beta$ is a contradiction. The problem: the valuation making $\alpha$ true and the one making $\alpha \longrightarrow \beta$ true need not be the same.

**(iii) True.** Choose a valuation $v$ with $v(\alpha) = 1$. Because $\alpha \longrightarrow \beta$ is a tautology, $v(\alpha \longrightarrow \beta) = 1$, hence $v(\beta) = 1$. So $\beta$ is satisfiable.

**(iv) True.** Choose a valuation $v$ with $v(\alpha \longrightarrow \beta) = 1$. Since $\alpha$ is a tautology, also $v(\alpha) = 1$, hence $v(\beta) = 1$. So $\beta$ is satisfiable.

**(v) False.** Counterexample: $\alpha = p \wedge \sim p$ (a contradiction), $\beta = q$. An implication with an always false antecedent is a tautology, $\beta$ is satisfiable, but $\alpha$ is not satisfiable.

**Answer:** (i), (iii), (iv) are true; (ii) and (v) are false.

## Exercise 5

**$\{p,\ p \longrightarrow \sim p\}$:** the first formula forces $p = 1$, and then $p \longrightarrow \sim p = 1 \longrightarrow 0 = 0$. **Inconsistent.**

**$\{p,\ p \longrightarrow q,\ q\}$:** the valuation $p = q = 1$ makes all three true. **Consistent.**

**$\{p \longrightarrow r,\ q \longrightarrow r,\ p \vee q,\ \sim r\}$:** $\sim r$ forces $r = 0$. Then $p \longrightarrow r$ forces $p = 0$ and $q \longrightarrow r$ forces $q = 0$, so $p \vee q = 0$. No valuation works. **Inconsistent.** (Equivalently: by Exercise 2.5 the first three formulas entail $r$.)

## Exercise 6

**$\{p \longrightarrow q,\ \sim q\} \models \sim p$: true.** If both premises are true, then $q = 0$, and $p \longrightarrow q$ true with $q = 0$ forces $p = 0$, so $\sim p = 1$ (modus tollens).

**$\{p \longrightarrow r,\ q \longrightarrow r,\ p \vee q\} \models r \wedge p$: false.** Counterexample: $p = 0,\ q = 1,\ r = 1$. Then $p \longrightarrow r = 1$, $q \longrightarrow r = 1$, $p \vee q = 1$, but $r \wedge p = 0$. (The premises do entail $r$, but not $p$.)

**$\{p \longrightarrow q,\ q \longrightarrow r\} \models p \longrightarrow r$: true.** Suppose the conclusion is false: $p = 1, r = 0$. Then $p \longrightarrow q$ true forces $q = 1$, and then $q \longrightarrow r = 1 \longrightarrow 0 = 0$, a false premise. So whenever the premises are true the conclusion is true (hypothetical syllogism).

**$\{p \longrightarrow q,\ \sim q,\ (\sim p \vee r) \longrightarrow \sim r\} \models \sim r$: true.** From $\sim q$ we get $q = 0$; from $p \longrightarrow q$ we get $p = 0$. Then $\sim p \vee r = 1$, and the third premise gives $\sim r = 1$. The only valuation satisfying all premises is $p = q = r = 0$, and there $\sim r = 1$.

## Exercise 5.1

Introduce the simple sentences:

- $B$: the backup process completed successfully,
- $M$: the maintenance checks completed successfully,
- $S$: the database is in a safe state.

The set of sentences becomes

$$
\{B \longrightarrow S,\ M \longrightarrow S,\ B \vee M,\ \sim S\},
$$

which is exactly the third set of Exercise 5 (with $p, q, r$ renamed to $B, M, S$). $\sim S$ forces $S = 0$, then $B = 0$ and $M = 0$, contradicting $B \vee M$. **The set is inconsistent**: these four sentences cannot all be true.

## Exercise 7

Compute the first terms, using $1 \longrightarrow p \equiv p$ and $p \longrightarrow p \equiv 1$ (where $1$ stands for any tautology):

- $\alpha_0 = p$,
- $\alpha_1 = p \longrightarrow p \equiv 1$ (tautology),
- $\alpha_2 = \alpha_1 \longrightarrow p \equiv 1 \longrightarrow p \equiv p$,
- $\alpha_3 = \alpha_2 \longrightarrow p \equiv p \longrightarrow p \equiv 1$,
- and so on.

**Claim:** $\alpha_n \equiv p$ for even $n$ and $\alpha_n \equiv 1$ (a tautology) for odd $n$.

**Proof by induction.** The case $n = 0$ is $\alpha_0 = p$. If $n$ is even and $\alpha_n \equiv p$, then $\alpha_{n+1} \equiv p \longrightarrow p$, a tautology. If $n$ is odd and $\alpha_n$ is a tautology, then $\alpha_{n+1} \equiv 1 \longrightarrow p \equiv p$. $\square$

Since $p$ itself is not a tautology:

$$
\boxed{\alpha_n \text{ is a tautology exactly for odd } n.}
$$

## Exercise 8

The formula $(\alpha_1 \wedge \ldots \wedge \alpha_n) \longrightarrow \beta$ **is a tautology**, that is $\{\alpha_1, \ldots, \alpha_n\} \models \beta$.

**Reason.** The implication could be false only in a valuation $v$ with $v(\alpha_1) = \ldots = v(\alpha_n) = 1$ and $v(\beta) = 0$. But such a $v$ would make all formulas of $\{\alpha_1, \ldots, \alpha_n, \sim\beta\}$ true, contradicting its inconsistency.

Moreover, since $\{\alpha_1, \ldots, \alpha_n\}$ is consistent, there is a valuation making all $\alpha_i$ true, and in it $\beta$ is true too. So $\beta$ is satisfiable, and the implication is not "vacuously" true merely because its antecedent is a contradiction.

## Exercise 9

**Yes**, provided we use infinitely many propositional variables $p_1, p_2, p_3, \ldots$ (as KRZ allows). Take

$$
\alpha_i = p_1 \vee p_2 \vee \ldots \vee p_i .
$$

- $\alpha_i \longrightarrow \alpha_{i+1}$ is a tautology: $\alpha_{i+1} = \alpha_i \vee p_{i+1}$, and $x \longrightarrow (x \vee y)$ is always true.
- $\alpha_{i+1} \longrightarrow \alpha_i$ is not a tautology: the valuation $p_{i+1} = 1$ and $p_1 = \ldots = p_i = 0$ gives $1 \longrightarrow 0 = 0$.

**Remark.** With only finitely many variables, say $k$ of them, this is impossible: there are only $2^{2^k}$ pairwise non-equivalent formulas, and in such a chain all $\alpha_i$ would have to be pairwise non-equivalent (if $\alpha_i \equiv \alpha_j$ with $i < j$, then $\alpha_{i+1} \longrightarrow \alpha_i$ would be a tautology because $\alpha_{i+1} \longrightarrow \alpha_j \equiv \alpha_i$).

## Exercise 10*

Only one variable $p$ occurs, so the formula is a tautology exactly when it is true both for $p = 1$ and for $p = 0$.

**Step 1: the value of a left-nested implication.** Let $b_1, \ldots, b_n \in \{0, 1\}$ and define

$$
V_1 = b_1, \qquad V_k = V_{k-1} \longrightarrow b_k .
$$

- If $b_k = 1$, then $V_k = 1$, whatever $V_{k-1}$ is.
- If $b_k = 0$, then $V_k = \sim V_{k-1}$: a $0$ flips the value.

So the value is decided by the *end* of the sequence. Let $t$ be the number of $0$s at the end of $(b_1, \ldots, b_n)$ (after the last $1$; if there is no $1$ at all, $t = n$). If there is a last $1$, then $V = 1$ right after it, and each of the $t$ zeros flips the value, so $V_n = 1$ iff $t$ is even. If there is no $1$, then $V_1 = 0$ and it is flipped $n - 1$ times, so $V_n = 1$ iff $n - 1$ is odd, iff $t = n$ is even. In every case:

$$
V_n = 1 \iff \text{the number of trailing zeros of } (b_1, \ldots, b_n) \text{ is even.}
$$

**Step 2: the two valuations.**

- For $p = 1$: $p^1 = p$ has value $1$ and $p^0 = \sim p$ has value $0$, so $b_k = i_k$.
- For $p = 0$: the values are reversed, $b_k = 1 - i_k$.

The formula is a tautology iff both the sequence $(i_1, \ldots, i_n)$ and its complement have an even number of trailing zeros. Trailing zeros of the complement are trailing ones of $(i_1, \ldots, i_n)$.

- If $i_n = 0$: the sequence has no trailing ones ($0$, even), so we need an even number of trailing zeros.
- If $i_n = 1$: no trailing zeros, so we need an even number of trailing ones.

$$
\boxed{\text{The formula is a tautology iff the last block of equal symbols in } (i_1, \ldots, i_n) \text{ has even length.}}
$$

**Checks.**

- $n = 1$: the last block has length $1$, so $p$ and $\sim p$ are not tautologies. Correct.
- $(1, 1)$: $p \longrightarrow p$ is a tautology; $(0, 0)$: $\sim p \longrightarrow \sim p$ is a tautology; $(1, 0)$: $p \longrightarrow \sim p \equiv \sim p$ is not. Correct.
- $(1, 0, 0)$: $(p \longrightarrow \sim p) \longrightarrow \sim p \equiv \sim p \longrightarrow \sim p$, a tautology; the last block $0, 0$ has length $2$. Correct.
- All ones, of length $n + 1$, gives the formula $\alpha_n$ of Exercise 7: a tautology iff $n + 1$ is even, iff $n$ is odd, in agreement with Exercise 7.

(The rule was also checked by computer for all sequences up to length $12$.)
