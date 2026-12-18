# Discrete Mathematics (dr Popieluch): Exercises 1, Propositional Logic

> Translated from `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`, pages 1 to 2.
> The complete exercise set is split by chapter across the files `01__ex__…` to `07__ex__…` in this folder.
> In the original some items are printed in red or blue; this seems to mark the items worked through in class and carries no other meaning.

## Title block of the exercise set

**WSB Merito, Warsaw**
**DISCRETE MATHEMATICS**
**Exercises (tutorials)**
**dr Mariusz Popieluch**

Chapters of the set and where they live in this folder:

1. Elements of logic: classical propositional calculus (KRZ), file `01__ex__propositional-logic.md`
2. Elements of logic: classical first-order predicate calculus (KRP), file `02__ex__predicate-logic.md`
3. Recurrences, file `03__ex__recurrences.md`
4. Proof methods, file `04a__ex__proof-methods.md`; Combinatorics and counting methods, file `04b__ex__combinatorics.md`
5. Relations, file `05__ex__relations.md`
6. Asymptotics and computational complexity (of algorithms), file `06__ex__asymptotics.md`
7. Graphs, file `07__ex__graphs.md`

## 1. Elements of logic (classical propositional calculus, KRZ)

- Syntax of the language of KRZ,
- Semantics of KRZ, the truth table method, valuations and interpretations,
- Logical properties of formulas (tautologies, contradictions, …),
- Logical relations between pairs of formulas (equivalence, …), consistency of a set of formulas, logical entailment.

## Exercise 0

Let $s$ be a string of length $2$ made of symbols from $\{0, 1, 2\}$, and define the propositions $a, b, c, d$ as follows:

| | |
|---|---|
| $a$ = "the first symbol of $s$ is $0$" | $c$ = "the second symbol of $s$ is $1$" |
| $b$ = "the first symbol of $s$ is $1$" | $d$ = "the second symbol of $s$ is $2$" |

Determine the sets $A_1$, $A_2$ and $A_3$ which contain, respectively, the strings satisfying conditions 1, 2 and 3.

$$
(1)\ (a \vee b) \wedge (c \vee d) \qquad\quad
(2)\ \sim(a \vee b) \wedge (c \vee d) \qquad\quad
(3)\ (\sim a \vee b) \wedge (c \vee \sim d)
$$

## Exercise 1

Evaluate the following formulas for the given valuations.

| Formula | Valuation |
|---|---|
| $(p \vee q) \longrightarrow (p \wedge q)$ | $v(p) = 1,\ v(q) = 0$ |
| $((p \vee q) \wedge \sim p) \longrightarrow \sim q$ | $v(p) = v(q) = 1$ |
| $(p \vee q) \longrightarrow \sim(p \wedge q)$ | $v(p) = v(q) = 0$ |
| $(p \longrightarrow q) \equiv (\sim q \longrightarrow \sim p)$ | $v(p) = 0,\ v(q) = 1$ |

## Exercise 2

Evaluate the following formulas for **all** valuations. That is, determine and show by the truth table method which of the following KRZ formulas are *tautologies*, *contradictions*, *satisfiable*.

1. $(p \vee q) \longrightarrow p$
2. $p \longrightarrow (p \wedge q)$
3. $(p \longrightarrow (p \wedge q)) \longrightarrow (\sim p \vee (p \wedge q))$
4. $((p \longrightarrow p) \longrightarrow p) \equiv \sim p$
5. $(((p \longrightarrow r) \wedge (q \longrightarrow r)) \wedge (p \vee q)) \longrightarrow r$

## Exercise 3

Determine and show by the truth table method the logical relation between the following pairs of formulas $\alpha, \beta$: are they *contradictory*, *contraries*, *equivalent*, does the first *logically imply* the second or the other way round, or does *none of these relations hold*?

| $\boldsymbol{\alpha}$ | $\boldsymbol{\beta}$ |
|---|---|
| $p \longrightarrow q$ | $\sim q \longrightarrow \sim p$ |
| $\sim(p \longrightarrow (p \wedge q))$ | $p \wedge (\sim p \vee \sim q)$ |
| $p \wedge q$ | $\sim p \vee \sim q$ |
| $p \wedge q$ | $p \vee q$ |
| $p \wedge (p \longrightarrow q)$ | $p \wedge \sim q$ |

## Exercise 4

Let the symbols $\alpha$ and $\beta$ denote propositional formulas of KRZ. Which of the following statements are true? Justify your answer.

- (i) If $\alpha \longrightarrow \beta$ is a tautology and $\alpha$ is a tautology, then $\beta$ is a tautology.
- (ii) If $\alpha \longrightarrow \beta$ is satisfiable and $\alpha$ is satisfiable, then $\beta$ is satisfiable.
- (iii) If $\alpha \longrightarrow \beta$ is a tautology and $\alpha$ is satisfiable, then $\beta$ is satisfiable.
- (iv) If $\alpha \longrightarrow \beta$ is satisfiable and $\alpha$ is a tautology, then $\beta$ is satisfiable.
- (v) If $\alpha \longrightarrow \beta$ is a tautology and $\beta$ is satisfiable, then $\alpha$ is satisfiable.

## Exercise 5

Determine whether the following sets of KRZ formulas are consistent.

- $\{p,\ p \longrightarrow \sim p\}$
- $\{p,\ p \longrightarrow q,\ q\}$
- $\{p \longrightarrow r,\ q \longrightarrow r,\ p \vee q,\ \sim r\}$

## Exercise 6

Determine whether the following expressions are true. (Hint: they say that the KRZ formula on the right of $\models$ logically follows from the set of formulas on the left of $\models$.) If the relation of logical entailment does not hold, give a counterexample.

- $\{p \longrightarrow q,\ \sim q\} \models \sim p$
- $\{p \longrightarrow r,\ q \longrightarrow r,\ p \vee q\} \models r \wedge p$
- $\{p \longrightarrow q,\ q \longrightarrow r\} \models p \longrightarrow r$
- $\{p \longrightarrow q,\ \sim q,\ (\sim p \vee r) \longrightarrow \sim r\} \models \sim r$

## Exercise 5.1

Determine whether the following set of sentences is consistent:

{ If the backup process completed successfully, then the database is in a safe state. If the maintenance checks completed successfully, then the database is in a safe state. The backup process or the maintenance checks completed successfully. The database is not in a safe state. }

## Exercise 7

Consider the following sequence of KRZ formulas for $n \in \mathbb{N}$:

$$
\alpha_0 = p, \qquad \alpha_{n+1} = (\alpha_n) \longrightarrow p.
$$

For which $n \in \mathbb{N}$ is the sentence $\alpha_n$ a tautology?

## Exercise 8

If $\{\alpha_1, \alpha_2, \ldots, \alpha_n\}$ is a consistent set of KRZ formulas and $\{\alpha_1, \alpha_2, \ldots, \alpha_n, \sim\beta\}$ is an inconsistent set, what can we say about the formula $(\alpha_1 \wedge \alpha_2 \wedge \ldots \wedge \alpha_n) \longrightarrow \beta$?

## Exercise 9

Is there an infinite sequence of KRZ formulas $\alpha_1, \alpha_2, \alpha_3, \ldots$ such that all the formulas $\alpha_i \longrightarrow \alpha_{i+1}$ are tautologies, while none of the formulas $\alpha_{i+1} \longrightarrow \alpha_i$ is a tautology?

## Exercise 10*

Let $p^0$ denote $\sim p$ and let $p^1$ denote $p$. For which sequences $(i_1, \ldots, i_n) \in \{0, 1\}^n$ is the KRZ formula

$$
\Big(\ldots\big((p^{i_1} \longrightarrow p^{i_2}) \longrightarrow p^{i_3}\big) \longrightarrow \ldots\Big) \longrightarrow p^{i_n}
$$

a tautology?
