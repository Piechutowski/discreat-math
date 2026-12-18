# Discrete Mathematics (dr Popieluch): Exercises, Complete Set (*Ćwiczenia, komplet*)

> Translated from `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf` (29 pages), the whole document in one file.
> Polish terms are given in italics in parentheses, e.g. **tautology** (*tautologia*), so you can match them with the original.
> In the original some items are printed in colour (red, blue, green, purple); this seems to mark items worked through in class. Answers and hints the teacher printed in light grey are kept and marked as the teacher's. Exercise numbers are kept exactly as printed, even where they repeat or are out of order.

<div style="text-align: center">

**WSB Merito, Warsaw**\
**DISCRETE MATHEMATICS** (*Matematyka dyskretna*)\
**Exercises** (*Ćwiczenia*)\
**dr Mariusz Popieluch**

</div>

## 1. Elements of logic (classical propositional calculus, KRZ) (*Elementy logiki, klasyczny rachunek zdań*)

- Syntax of the language of KRZ (*syntaktyka języka KRZ*),
- Semantics of KRZ (*semantyka KRZ*), the truth table method (*metoda tabelkowa*), valuations (*wartościowania*) and interpretations (*interpretacje*),
- Logical properties of formulas (*własności logiczne formuł*): tautologies, contradictions, …,
- Logical relations between pairs of formulas (equivalence, …), consistency of a set of formulas (*spójność zbioru formuł*), logical entailment (*wynikanie logiczne*).

### Exercise 0 (*Zadanie 0*)

Let $s$ be a string (*ciąg*) of length $2$ made of symbols from $\{0, 1, 2\}$, and define the propositions $a, b, c, d$ as follows:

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

### Exercise 1

Evaluate the following formulas for the given valuations (*wartościowania*).

| Formula | Valuation |
|---|---|
| $(p \vee q) \longrightarrow (p \wedge q)$ | $v(p) = 1,\ v(q) = 0$ |
| $((p \vee q) \wedge \sim p) \longrightarrow \sim q$ | $v(p) = v(q) = 1$ |
| $(p \vee q) \longrightarrow \sim(p \wedge q)$ | $v(p) = v(q) = 0$ |
| $(p \longrightarrow q) \equiv (\sim q \longrightarrow \sim p)$ | $v(p) = 0,\ v(q) = 1$ |

### Exercise 2

Evaluate the following formulas for **all** valuations. That is, determine and show by the truth table method which of the following KRZ formulas are *tautologies* (*tautologie*), *contradictions* (*sprzeczności*), *satisfiable* (*spełnialne*).

1. $(p \vee q) \longrightarrow p$
2. $p \longrightarrow (p \wedge q)$
3. $(p \longrightarrow (p \wedge q)) \longrightarrow (\sim p \vee (p \wedge q))$
4. $((p \longrightarrow p) \longrightarrow p) \equiv \sim p$
5. $(((p \longrightarrow r) \wedge (q \longrightarrow r)) \wedge (p \vee q)) \longrightarrow r$

### Exercise 3

Determine and show by the truth table method (*metoda tabelek prawdziwościowych*) the logical relation between the following pairs of formulas $\alpha, \beta$: are they *contradictory* (*sprzeczne*), *contraries* (*przeciwieństwa*), *equivalent* (*równoważne*), does the first *logically imply* (*logicznie implikuje*) the second or the other way round, or does *none of these relations hold*?

| $\boldsymbol{\alpha}$ | $\boldsymbol{\beta}$ |
|---|---|
| $p \longrightarrow q$ | $\sim q \longrightarrow \sim p$ |
| $\sim(p \longrightarrow (p \wedge q))$ | $p \wedge (\sim p \vee \sim q)$ |
| $p \wedge q$ | $\sim p \vee \sim q$ |
| $p \wedge q$ | $p \vee q$ |
| $p \wedge (p \longrightarrow q)$ | $p \wedge \sim q$ |

### Exercise 4

Let the symbols $\alpha$ and $\beta$ denote propositional formulas (*formuły zdaniowe*) of KRZ. Which of the following statements are true? Justify your answer.

- \(i) If $\alpha \longrightarrow \beta$ is a tautology and $\alpha$ is a tautology, then $\beta$ is a tautology.
- \(ii) If $\alpha \longrightarrow \beta$ is satisfiable and $\alpha$ is satisfiable, then $\beta$ is satisfiable.
- \(iii) If $\alpha \longrightarrow \beta$ is a tautology and $\alpha$ is satisfiable, then $\beta$ is satisfiable.
- \(iv) If $\alpha \longrightarrow \beta$ is satisfiable and $\alpha$ is a tautology, then $\beta$ is satisfiable.
- \(v) If $\alpha \longrightarrow \beta$ is a tautology and $\beta$ is satisfiable, then $\alpha$ is satisfiable.

### Exercise 5

Determine whether the following sets of KRZ formulas are consistent (*spójne*).

- $\{p,\ p \longrightarrow \sim p\}$
- $\{p,\ p \longrightarrow q,\ q\}$
- $\{p \longrightarrow r,\ q \longrightarrow r,\ p \vee q,\ \sim r\}$

### Exercise 6

Determine whether the following expressions are true. (Hint: they say that the KRZ formula on the right of $\models$ logically follows from the set of formulas on the left of $\models$.) If the relation of logical entailment (*wynikanie logiczne*) does not hold, give a counterexample (*kontrprzykład*).

- $\{p \longrightarrow q,\ \sim q\} \models \sim p$
- $\{p \longrightarrow r,\ q \longrightarrow r,\ p \vee q\} \models r \wedge p$
- $\{p \longrightarrow q,\ q \longrightarrow r\} \models p \longrightarrow r$
- $\{p \longrightarrow q,\ \sim q,\ (\sim p \vee r) \longrightarrow \sim r\} \models \sim r$

### Exercise 5.1

Determine whether the following set of sentences is consistent:

{ If the backup process completed successfully, then the database is in a safe state. If the maintenance checks completed successfully, then the database is in a safe state. The backup process or the maintenance checks completed successfully. The database is not in a safe state. }

### Exercise 7

Consider the following sequence of KRZ formulas for $n \in \mathbb{N}$:

$$
\alpha_0 = p, \qquad \alpha_{n+1} = (\alpha_n) \longrightarrow p.
$$

For which $n \in \mathbb{N}$ is the sentence $\alpha_n$ a tautology?

### Exercise 8

If $\{\alpha_1, \alpha_2, \ldots, \alpha_n\}$ is a consistent set of KRZ formulas and $\{\alpha_1, \alpha_2, \ldots, \alpha_n, \sim\beta\}$ is an inconsistent (*niespójny*) set, what can we say about the formula $(\alpha_1 \wedge \alpha_2 \wedge \ldots \wedge \alpha_n) \longrightarrow \beta$?

### Exercise 9

Is there an infinite sequence of KRZ formulas $\alpha_1, \alpha_2, \alpha_3, \ldots$ such that all the formulas $\alpha_i \longrightarrow \alpha_{i+1}$ are tautologies, while none of the formulas $\alpha_{i+1} \longrightarrow \alpha_i$ is a tautology?

### Exercise 10*

Let $p^0$ denote $\sim p$ and let $p^1$ denote $p$. For which sequences $(i_1, \ldots, i_n) \in \{0, 1\}^n$ is the KRZ formula

$$
\Big(\ldots\big((p^{i_1} \longrightarrow p^{i_2}) \longrightarrow p^{i_3}\big) \longrightarrow \ldots\Big) \longrightarrow p^{i_n}
$$

a tautology?

<div style="break-before: page"></div>

## 2. Elements of logic (classical first-order predicate calculus, KRP) (*klasyczny rachunek predykatów pierwszego rzędu*)

- Syntax of the language of KRP (*syntaktyka języka KRP*),
- Semantics of KRP: interpretations, satisfiability (*spełnialność*), models (*modele*), counterexamples (*kontrprzykłady*).

### Syntax of KRP (grammar, translations)

#### Exercise 1

Using the name constants (*stałe nazwowe*) $b$: Bolesław Chrobry (Boleslaus the Brave), $m$: Mieszko I, the function (*funkcja*) $f(x)$: the father of person $x$, and the predicates (*predykaty*)

- $Z(x)$: $x$ is green,
- $D(x)$: $x$ is made of wood,
- $M(x)$: $x$ is made of metal,
- $P(x, y)$: $x$ is the cause of $y$,
- $L(x, y)$: $x$ likes $y$,
- $LT(x, y, z)$: $x$ likes $y$ at the moment $z$,
- $P(x)$: $x$ is a doughnut,
- $x = y$: $x$ is equal to $y$ (or $x$ is $y$),

express the following sentences in the language of KRP:

- a\) Everything is green.
- b\) Some things are made of wood.
- c\) Every green thing is made of wood.
- d\) Some wooden things are not green.
- e\) Everything has some cause.
- f\) Some green things have no cause.
- g\) If there is a cause of everything, then everything has some cause.
- h\) If everything has some cause, then there is a cause of everything.
- i\) Every person who is liked returns the feeling.
- j\) Every person who is liked also likes someone.
- k\) (\*) Every person who is liked also likes someone, but without reciprocation.
- l\) Mieszko I is the father of Bolesław Chrobry.
- m\) Everybody has liked somebody at some time.
- n\) Nobody has ever liked anybody.
- o\) There is at least one doughnut.
- p\) There is only one doughnut.
- q\) There are at least two doughnuts.
- r\) There are exactly two doughnuts.
- s\) There are at most two doughnuts.

### Semantics of KRP (satisfiability, models)

#### Exercise 2

Give the truth values (*wartości logiczne*) of the following expressions, where the domain (*dziedzina*) is the set $\mathbb{N}$.

| | | |
|---|---|---|
| (a) $\forall m \exists n (2n = m)$ | (b) $\exists n \forall m (2m = n)$ | |
| (c) $\forall m \exists n (2m = n)$ | (d) $\exists n \forall m (2n = m)$ | (e') $\sim\exists m \exists n (2n = m)$ |
| (e) $\forall m \forall n \sim(2n = m)$ | (f) $\forall n \exists m (n < m)$ | (g) $\exists m \forall n (n < m)$ |

Give the truth values of the following expressions, where the domain is the set $\mathbb{R}$.

| | |
|---|---|
| (a) $\forall x \exists y (xy = 1)$ | (b) $\exists y \forall x (xy = 1)$ |
| (c) $\exists x \exists y (xy = 1)$ | (d) $\forall x \forall y [(x + y)^2 = x^2 + y^2]$ |
| (e) $\forall x \exists y [(x + y)^2 = x^2 + y^2]$ | (f) $\exists y \forall x [(x + y)^2 = x^2 + y^2]$ |
| (g) $\exists x \exists y [(x + 2y = 4) \wedge (2x - y = 2)]$ | (h) $\exists x \exists y [x^2 + y^2 + 1 = 2xy]$ |

> Hint (faint grey in the original, next to (h)): "not in $\mathbb{R}$".

#### Exercise 3

Determine the truth of the following sentences.

- \(a) $\exists_{x < 0} (x^2 > 1000)$
- \(b) $\forall_{x \in \mathbb{Z} \setminus \{0\}} \exists_{y \in \mathbb{Z} \setminus \{0\}} (xy = 1)$
- \(c) $\exists_{b \in \mathbb{N}} \forall_{a \in \mathbb{N}} (a + b = a)$
- \(d) $\forall_{x \in \mathbb{Q}} \big[x \neq 0 \longrightarrow \exists_{y \in \mathbb{Q}} (xy = 1)\big]$
- \(e) $\exists_{x \in \mathbb{R}} \forall_{y \in \mathbb{R}} \exists_{z \in \mathbb{R}} (z = y^2 \wedge xyz = 1)$

#### Exercise 4

The following expressions are laws of the calculus of quantifiers (*prawa rachunku kwantyfikatorów*). Give examples showing that the implications cannot be replaced by equivalences. That is, give counterexamples to the converse implications (*implikacje przeciwne*).

- \(a) $\models \big[(\forall x P(x)) \vee (\forall x Q(x))\big] \longrightarrow \big[\forall x (P(x) \vee Q(x))\big]$ (but not conversely)
- \(b) $\models \big[\exists x (P(x) \wedge Q(x))\big] \longrightarrow \big[(\exists x P(x)) \wedge (\exists x Q(x))\big]$ (but not conversely)
- \(c) $\models \big[\exists x \forall y\, \varphi(x, y)\big] \longrightarrow \big[\forall y \exists x\, \varphi(x, y)\big]$ (the law of swapping quantifiers, *prawo przestawiania kwantyfikatorów*)

The following three exercises are pasted into the sheet at this point (from another source, keeping its numbering):

**10.** Consider the sentence $\forall m \exists n [m + n = 7]$.

- \(a) Is this sentence true if each domain is the set $\mathbb{N}$?
- \(b) Is this sentence true if each domain is the set $\mathbb{Z}$?

**11.** Repeat exercise 10 for the sentence $\forall n \exists m [m + 1 = n]$.

**12.** Consider the sentence $\forall x \exists y [(x^2 + 1) y = 1]$.

- \(a) Is this sentence true if each domain is the set $\mathbb{N}$?
- \(b) Is this sentence true if each domain is the set $\mathbb{Q}$?
- \(c) Is this sentence true if each domain is the set $\mathbb{R}$?

#### Exercise 5

Using the language of arithmetic with equality (*język arytmetyki z równością*) $\{0, s, +, \times, <, =\}$ (here $s$ is the successor function, $s(x) = x + 1$), express the following properties and sentences:

- a\) Every number is equal to itself.
- b\) $P(x)$: $x$ is a prime number (*liczba pierwsza*).
- c\) $Q(x)$: $x$ is an even number (*liczba parzysta*).
- d\) $D(x, y)$: $x$ divides $y$ (without remainder).
- e\) $R(x)$: $x$ is an odd number (*liczba nieparzysta*).
- f\) There are infinitely many prime numbers.
- g\) Every even number greater than $2$ is the sum of two prime numbers (Goldbach's conjecture, *hipoteza Goldbacha*).

> Hints (faint grey in the original, next to b), c), d)):
>
> - b) $P(x) \equiv \forall y \forall z \big(\sim(x = s(0)) \wedge yz = x \longrightarrow (y = x \vee z = x)\big)$
> - c) $P(x) \equiv \exists y (x = y + y)$ (the letter $P$ is a slip for $Q$)
> - d) $D(x, y) \equiv \exists z (y = xz)$

#### Exercise 6

Using the language of set theory with equality (*język teorii mnogości z równością*), i.e. $\{\in, =\}$, and a universe of discourse (*uniwersum dyskursu*) consisting of sets only, express the following properties and sentences:

- a\) $P(x)$: $x$ is the empty set (*zbiór pusty*).
- b\) There is only one empty set.
- c\) $P(x, y)$: $x$ is a subset (*podzbiór*) of $y$.
- d\) $S(x, y)$: the union (*suma*) of the sets $x$ and $y$.
- e\) $W(x, y)$: the intersection (*część wspólna*) of the sets $x$ and $y$.
- f\) Every set has its power set (*zbiór potęgowy*).
- g\) Only sets exist.

#### Example from class (*Przykład z zajęć*)

Using the language of arithmetic with equality $\{0, s, +, \times, <, =\}$, express the property **$P(x)$: $x$ is a prime number.**

$$
P(x) \equiv \forall y \forall z \Big(x > s(0) \wedge \big(yz = x \longrightarrow (y = s(0) \vee z = s(0))\big)\Big)
$$

Or alternatively:

$$
P(x) \equiv \forall y \forall z \Big(x > s(0) \wedge \big(yz = x \longrightarrow (y = x \vee z = x)\big)\Big)
$$

Or alternatively, which is more literal:

$$
P(x) \equiv x > s(0) \wedge \sim\exists y \exists z \big(y > s(0) \wedge z > s(0) \wedge yz = x\big)
$$

<div style="break-before: page"></div>

## 3. Recurrences (*Rekurencje*)

> **Notes on the original layout:** some parts are printed in very light grey (apparently switched off for this year); they are kept and marked *(greyed out in the original)*. Parts printed in red (the teacher's emphasis) are in **bold**. The teacher alternates between *Zadanie* (Exercise) and *Pytanie* (Question); that distinction is kept.

### Useful formulas (*Przydatne wzory*)

$$
1 + 2 + 3 + \cdots + n = \frac{n(n+1)}{2}, \qquad n \in \mathbb{N}
$$

$$
ar^0 + ar^1 + ar^2 + ar^3 + \cdots + ar^{n-1} = a\left(\frac{1 - r^n}{1 - r}\right), \qquad \text{for } n \in \mathbb{N},\ r \neq 1.
$$

### Exercise 1: Number of operations of an algorithm (*Liczba operacji algorytmu*)

A certain computer algorithm performs twice as many operations when it is run with input data (*dane wejściowe*) of size $k$ as when it is run with input data of size $k - 1$ (where $k \geq 1$). When the algorithm is run with input data of size $1$, it performs $7$ operations.

- \(i) Find the recurrence equation (*równanie rekurencyjne*) for the number of operations **$p_n$** for input data of size $n$.
- \(ii) Find the explicit form (*forma jawna*) of this relation (*zależność*) by the iteration method (*metoda iteracji*).
- \(iii) Prove the correctness of the explicit form by mathematical induction (*indukcja matematyczna*). *(greyed out in the original)*

### Exercise 2.1: Number of edges in the Koch curve (*Liczba krawędzi w krzywej Kocha*)

Find a recursive formula (*wzór rekurencyjny*) for the number of edges (*krawędzie*) $K_n$ in the $n$-th iteration of the Koch curve. Its first four iterations are shown below.

![[v2ex03_p05_koch-curve.svg|680]]

- \(i) Find the recurrence equation for this relation.
- \(ii) Find the explicit form of this relation by the iteration method.

### Exercise 2.2: Number of edges in a complete graph (*Liczba krawędzi w grafie pełnym*)

Find a recursive formula for the number $\kappa_n$ of edges in the complete graph $K_n$, where $n$ denotes the number of vertices (*wierzchołki*). A complete graph (*graf pełny*) is a graph (without loops, *pętle*) in which every vertex is joined by one and only one edge to every other vertex. The first $5$ complete graphs are shown below:

![[v2ex03_p05_complete-graphs.svg|680]]

(The items are numbered (iii) to (v) in the original.)

- \(iii) Find the recurrence equation for this relation.
- \(iv) Find the explicit form of this relation by the iteration method.
- \(v) Prove the correctness of the explicit form by mathematical induction. *(greyed out in the original)*

### Exercise 3.1

In how many ways can a set be divided into **two** non-empty sets (*niepuste zbiory*)? Find the recurrence equation for the number $p_n$ of such partitions (*podziały*) of an $n$-element set, then find the explicit form of this relation by the iteration method *(the rest of the sentence is greyed out in the original:)* and prove its correctness by mathematical induction. $p_1 = 0,\ p_2 = 1,\ p_n = 2p_{n-1} + 1$.

- \(i) Find the recurrence equation for this relation.
- \(ii) Find the explicit form of this relation by the iteration method.
- \(iii) Prove the correctness of the explicit form by mathematical induction. *(greyed out in the original)*

### Exercise 3.2

In how many ways can a set be divided into **three** non-empty sets?

- \(i) Find the recurrence equation for the number $p_n$ of such partitions of an $n$-element set. (N.B. the *explicit formula* (*wzór jawny*) for the partition into two non-empty subsets may be useful.)
- \(ii) Find the explicit form of this relation by the iteration method.

### Exercise 4

We have a box of size $2 \times n$. We want to place $1 \times 2$ domino tiles (*kostki domina*) in it so that there are no empty spaces and the box is exactly filled (covered) by the tiles (the tiles are blank, with no dots painted on them). In how many ways can we do this? **Find a recursive formula for $k_n$: the number of ways in which we can place the domino tiles in a box of size $2 \times n$.** One of the possible arrangements for $n = 12$, i.e. $2 \times 12$, is shown below.

![[v2ex03_p06_domino-2x12.svg|460]]

### Exercise 5

This is similar to the previous exercise, except that this time we have not only tiles of size $1 \times 2$ but also tiles of size $2 \times 2$. An example arrangement for $n = 12$, i.e. $2 \times 12$, is shown below.

![[v2ex03_p06_domino-squares-2x12.svg|460]]

### Question 6

Find the explicit formula by the iteration method for $a_k = a_{k-1} + k$ for $k > 0$, where $a_0 = 4$.

### Exercise 7

Find the explicit formula by the iteration method for $s_k = s_{k-1} + 2k$ for $k \geq 0$, where $s_0 = 3$.

### Question 8

Find the explicit formula by the iteration method for $a_k = 3a_{k-1} + 2$ for $k > 0$, where $a_0 = 1$.

### Question 8.1

Find the explicit formula by the iteration method for $a_k = 5a_{k-1} + 3$ for $k > 0$, where $a_0 = 1$.

### Exercise 9

Find the explicit formula for $t_n$ by the iteration method: $t_0 = 1$, $t_n = t_{n-1} + 3^{n-1}$ for $n \geq 1$.

### Exercise 10

Find the explicit formula by the iteration method for $c_k = 2c_{k-1} - 1$ for $k \geq 0$, where $c_0 = 1$.

### Question 11

Find the explicit formula, by any method, for the recursive formula

$$
b_k = 7b_{k-1} - 10b_{k-2}, \quad \text{for } k \geq 2, \text{ where } b_0 = 2,\ b_1 = 2.
$$

### Exercise 12

Find the explicit formula for $b_k = 4b_{k-1} - 4b_{k-2}$ for $k \geq 2$, where $b_0 = 1$, $b_1 = 3$.

### Exercise 13

Find the explicit formula for $a_k = 2a_{k-1} + 3a_{k-2}$ for $k \geq 2$, where $a_0 = 1$, $a_1 = 2$.

### Exercise 14

In how many different ways $s_n$ can one climb a staircase (*schody*) made of $n$ steps (*stopnie*), if at each stride one can climb $1$ or $2$ steps? Give a recursive formula for $s_n$.

### 15

**Let $p_n$ be the number of all subsequences (*podciągi*) of the sequence (*ciąg*) $a_1 a_2 a_3 a_4 \ldots a_{n-1} a_n$, where $a_i \neq a_j$ for all $i \neq j$. It should also be added that the empty sequence (*ciąg pusty*) $\varepsilon$, of length zero, is a subsequence of every sequence.**

### Exercise 16

Let $\Sigma = \{a, b, c\}$. We are interested in the number $s_n$ of words (*słowa*) of length $n$ that do not contain the string $aa$. First find $s_1$, $s_2$, $s_3$, and then find a recurrence equation for $s_n$. Repeat this question for $\Sigma = \{a, b, c, d\}$.

### Exercise 17

Let $\Sigma = \{a, b, c\}$. We are interested in the number $s_n$ of words of length $n$ that do not contain the string $ab$. First find $s_1$, $s_2$, $s_3$, and then find a recurrence equation for $s_n$. Repeat this question for $\Sigma = \{a, b, c, d\}$.

### Exercise 18

**(i) Let $\Sigma = \{a, b\}$. We are interested in the number $s_n$ of words of length $n$ that contain an even number of the symbol $a$. First find $s_1$, $s_2$, $s_3$, and then find a recurrence equation for $s_n$.**

**(ii) Repeat for $\Sigma = \{a, b, c\}$.**

### Exercise 19*

Let $\Sigma = \{1, 2, 3, 4\}$. We are interested in the number $s_n$ of words of length $n$ that do not contain the string $344$. First find $s_1$, $s_2$, $s_3$, and then find a recurrence equation for $s_n$.

### Answers given in the sheet (*odpowiedzi*)

The sheet (page 7) gives two answers as excerpts from an English textbook (the excerpts refer to the book's own numbering, e.g. formula (5.8.12)).

**Exercise 12 (answer)**

> Now substitute $C = 1$ and $D = \frac{1}{2}$ into formula (5.8.12) to conclude that
>
> $$b_n = 2^n + \frac{1}{2}n2^n = 2^n\left(1 + \frac{n}{2}\right) \qquad \text{for all integers } n \geq 0.$$

**Exercise 13 (answer)**

> a. If for all $k > 2$, $t^k = 2t^{k-1} + 3t^{k-2}$ and $t \neq 0$ then $t^2 = 2t + 3$ [by dividing by $t^{k-2}$], and so $t^2 - 2t - 3 = 0$. But $t^2 - 2t - 3 = (t - 3)(t + 1)$; hence $t = 3$ or $t = -1$.

(The excerpt for Exercise 13 stops at the characteristic roots, *pierwiastki charakterystyczne*.)

<div style="break-before: page"></div>

## 4. Proof methods (*Metody dowodzenia*)

> **Notes on the original layout:** the sheet numbers both this chapter and the next one (combinatorics) as "4.". Item f) of part 2 is printed in red (the teacher's emphasis) and shown in **bold**. The coin puzzle has no letter in the original (it sits between g) and i), so it is item h)); the sheet also has two items labelled l) (the second one would be m)). The original labels are kept.

- The direct method (*metoda bezpośrednia*, wprost)
- Indirect methods (*metody niewprost*): contraposition (*kontrapozycja*), reduction to a contradiction (*sprowadzenie do sprzeczności*, reductio ad absurdum)
- Mathematical induction (*indukcja matematyczna*), exercises from the notebook

### 1. Prove the following theorems by mathematical induction

a\) Exercises from the notebook (*zadania z zeszytu*).

b\) A number of the form $n^3 - n$ is divisible (*podzielna*) by $3$, for all $n \in \mathbb{N}$.
   (Hint written next to it: $n(n^2 - 1) = n(n-1)(n+1) = (n-1)n(n+1)$.)

c\) A number of the form $7^n - 1$ is divisible by $6$, for all $n \in \mathbb{N}$.

d\) A number of the form $2^{2n} - 1$ is divisible by $3$, for all $n \in \mathbb{N}$.

e\) A number of the form $3^n + 7^n$ is divisible by $10$, for all *odd* $n \in \mathbb{N}$.

f\) The number of all subsets of an $n$-element set is $2^n$.

g\) Having coins with denominations (*nominały*) of 2 grosz and 5 grosz, one can form any sum of $n$ grosz, for $n \geq 4$.

*(h)* We have a collection of $3^n$ identical gold coins, except for one counterfeit (lighter) coin made of lead and painted gold. We also have a balance scale (*waga szalkowa*). Show that the counterfeit (*fałszywa*) coin can be found by making $n$ weighings (*pomiary*).

i\) $\displaystyle\sum_{k=1}^{n} (2k - 1) = n^2$. A similar example: $2 + 6 + 10 + \cdots + (4n - 2) = 2n^2$.

j\) $\displaystyle\sum_{k=1}^{n} k \cdot k! = (n + 1)! - 1$

k\) $2^n > 2n$ for all $n > 2$.

l\) $2^n < n!$ for all $n > 3$.

l\) $3^n > 2n + 1$ for all $n > 1$.

n\) The smallest number of moves required to move a *Tower of Hanoi* (*Wieża Hanoi*) made of $n$ disks is $2^n - 1$.

o\) $\displaystyle\sum_{k=1}^{n} (8k - 5) = 4n^2 - n$

p\) $\displaystyle\prod_{k=2}^{n} \left(1 - \frac{1}{k}\right) = \frac{1}{n}$

r\) $\displaystyle\prod_{k=2}^{n} \left(1 - \frac{1}{k^2}\right) = \frac{n+1}{2n}$

### 2. Prove by any method

a\) $\displaystyle\binom{n}{2} = \frac{n(n-1)}{2}$

b\) $\displaystyle\sum_{k=0}^{n} \binom{n}{k} = 2^n$

c\) If $3n + 2$ is an even number (*liczba parzysta*), then $n$ is also an even number, for all $n \in \mathbb{Z}$.

d\) For all $n \in \mathbb{N}$, a number of the form $n^2 + 3n + 2$ is not a prime number (*liczba pierwsza*).

e\) $\displaystyle\binom{n}{k} = \binom{n-1}{k} + \binom{n-1}{k-1}$

f\) **Prove $A \setminus B = A \setminus (A \cap B)$ for arbitrary sets $A$ and $B$.**

g\) Prove $(A \cap B) \cup (A \cap B^c) = A$ for arbitrary sets $A$ and $B$.

h\) Prove De Morgan's laws (*prawa De Morgana*) for sets: $(A \cup B)^c = A^c \cap B^c$ and $(A \cap B)^c = A^c \cup B^c$.

<div style="break-before: page"></div>

## 4. Combinatorics and counting methods (topics for two lectures) (*Kombinatoryka i metody zliczania*)

> **Notes on the original layout:** the teacher's numbering restarts in every sub-section and sometimes repeats (for example there are two exercises "25." and two "6."); it is kept exactly as in the sheet, and the sub-section headings tell them apart. Answers and hints printed in light grey are marked as *Teacher's answer* or *Teacher's hint*; a few were written in English in the original and are reproduced as they are, with only small typos fixed.

- Permutations (*permutacje*), variations (*wariacje*), combinations (*kombinacje*)
- Counting through the complement of a set (*metoda zliczania poprzez zliczenie dopełnienia zbioru*), the inclusion-exclusion principle (*zasada włączeń i wyłączeń*)
- Combinations with repetition (*kombinacje z powtórzeniami*, the stars and bars method), partitions of a set (*podziały zbioru*)
- The pigeonhole principle (*zasada szufladkowa Dirichleta*)

### Permutations, variations, combinations (*Permutacje, wariacje, kombinacje*)

#### 1. Warm-up exercises (*Zadania na rozgrzewkę*)

\(a) How many 5-digit integers are there?

\(b) How many passwords of length 5 can be made from the (16) symbols of the hexadecimal system?

\(c) In how many ways can the following series of actions be performed: toss a coin 10 times, then roll a die 10 times, then pick a card from a deck of playing cards?

\(d) In how many different ways can 10 people be arranged on 10 chairs placed in a row?

\(e) In how many different ways can 10 people be arranged on 4 chairs?

\(f) How many different permutations (*permutacje*) of the letters of the word MISSISSIPPI are there?

\(g) How many 16-bit binary strings (*ciągi binarne*) contain exactly 7 ones?

\(h) How many 16-bit binary strings contain at most 3 ones?

\(i) How many 16-bit binary strings contain at least 1 one?

\(j) How many natural numbers in the set $\{1, 2, \ldots, 100\}$ are divisible by 3 or by 7?

\(k) A drawer contains white, red and green socks. Without switching on the light, how many socks must you take out to be sure that you have a matching pair?

\(l) Let $S$ be the set of all sequences of length ten made of the digits 0, 1 and 2. For example, the sequence 0211012201 belongs to $S$.

- \(i) How many elements does the set $S$ have?
- \(ii) How many sequences in $S$ have exactly 3 zeros and 7 ones?
- \(iii) How many sequences in $S$ have exactly 3 zeros, 4 ones and 3 twos?
- \(iv) How many sequences in $S$ have exactly 3 zeros?
- \(v\*) How many sequences in $S$ have at least 1 zero, at least 1 one and at least 1 two?

#### 2.

In how many ways can the letters of the word KOMPUTER be arranged (*uporządkowanie*) in a row

- a\) if the letters K, O and M must stay next to each other in this order?
- b\) if the letters K, O and M must stay next to each other in any order?
- c\) if the letters K and O are not next to each other?
- d\) if no two of the letters K, O and M are next to each other?

#### 2.1

In how many different ways can the letters of the word WIELKOPOLSKA be arranged in a row so that the letters O are not next to each other? (Hint: it is worth trying the method of counting the complement (*dopełnienie*) of the required set.)

#### 3.

Bolek and Lolek take seats in the same, empty row of a cinema. The row has 20 seats. In how many ways can they do this if they sit anywhere?

#### 4.

\(a) How many four-digit numbers can be formed using only the digits 3, 4, 5, 6 and 7?

\(b) How many of the numbers from part (a) have some repeated digits?

\(c) How many of the numbers from part (a) are even?

\(d) How many of the numbers from part (a) are greater than 5000?

#### 5.

Two sets are given: $X = \{a, b, c\}$ and $Y = \{1, 2, 3, 4, 5, 6, 7, 8\}$.

\(a) How many injective (one-to-one) functions (*funkcje różnowartościowe*) are there that are defined on the set $Y$ and take values in the set $X$?

\(b) How many injective functions are there that are defined on the set $X$ and take values in the set $Y$? *Teacher's answer:* $8 \cdot 7 \cdot 6$

\(c) How many functions in total are there that are defined on the set $X$ and take values in the set $Y$? *Teacher's answer:* $8^3$

#### 6.

If there are 25 stations on a railway line, how many single one-way tickets must be printed so that a passenger can travel from every station to every other station?

#### 7.

We consider all ten-digit natural numbers whose decimal notation may contain only the digits 1, 2, 3, where the digit 1 appears exactly three times. Justify that there are 15 360 such numbers.

#### 8.

How many 8-digit numbers are there in which the first digit is odd and exactly three zeros appear?

#### 9.

How many 8-digit numbers are there in which the consecutive digits form a decreasing sequence (*ciąg malejący*)?

#### 10\*.

Four apples and seven pears are arranged in a row. How many arrangements are possible in which no apple is next to another apple?

#### 11\*.

From the numbers of the set $\{1, 2, 3, 4, 5, 6, 7, 9\}$ (which has 8 elements) we form eight-element sequences in which the numbers do not repeat. How many sequences can be formed in which no two even numbers are next to each other?

*Teacher's answer (originally in English):* We consider the odd numbers, of which there are 5 in total, and consider them spread out with spaces between them, like so (\_ denotes a space and o(k) denotes the odd numbers): \_o1\_o2\_o3\_o4\_o5\_. Those spaces (of which there are 6) are where we can place the remaining 3 even numbers. So there are $C(6,3)$ ways to place the 3 even numbers. We multiply that number by $3!$ to account for all their permutations, and finally we multiply that by $5!$ to account for all permutations of the odd numbers. Hence the answer is: $C(6,3) \cdot 3! \cdot 5!$.

#### 12\*.

We have 10 people and 10 chairs. In how many different ways can all 10 people be seated when the chairs are placed in a circle? (NB: a circle has no beginning or end, unlike a row or a line.)

#### 13.

7 points have been marked on a circle.

a\) How many triangles are there whose vertices are three of these points on the circle?

b\) How many polygons in total are there whose vertices are chosen from these points on the circle?

![[v2ex04b_p10_circle-seven-points.svg|300]]

#### 14.

In the figure below, how many pairs of small squares are there that do not share a side?

![[v2ex04b_p10_cross-squares.svg|260]]

#### 15\*.

A bag contains 20 balls, 4 balls of each of 5 colours. Each of the 20 balls is numbered. 3 balls are taken out of the bag (at once, 3 at a time). In how many ways can 3 balls be taken out of the bag so that each is of a different colour?

*Teacher's answer (originally in English):* $C(5,3) \cdot 4^3$. Explanation: first we choose one ball of some colour from the 4 of that colour. This can be done in $C(4,1)^3$ ways, which is equal to $4^3$. Next, there are $C(5,3)$ ways of choosing the 3 different colours out of 5.

#### 16. (Homework)

How many shortest paths (*najkrótsze ścieżki*, that is, only steps to the right and upwards) are there between point A and point B? How many shortest paths between point A and point B pass through point C?

![[v2ex04b_p11_grid-paths.svg|320]]

(The thick line is one example of such a path.)

#### 17.

In how many ways can the letters of the word MRĄGOWO be arranged in a row so that the letters O are not next to each other? (Hint: it is worth trying the method of counting the complement of the required set.)

#### 18.

In a chess tournament every player played exactly one game against every other player. In total 120 games were played. How many players took part in the tournament?

#### 19.

At a party everyone shook hands with every other person. In total there were 66 handshakes. How many people were at the party?

#### 20.

A fruit basket contains $n$ apples and 6 pears. If there are 150 ways of choosing two apples together with two pears, how many apples are in the basket?

#### 21.

How many teams (*zespoły*) of 7 people chosen from a group of 12 people can be formed?

#### 22.

How many teams of 5 people chosen from a group of 12 people can be formed, assuming that

- a\) two of them, Alicja and Beata, do not want to be in the same team?
- b\) Ania and Beata from the group of 12 insist on working as a pair (so each team must contain both of them or neither)?

#### 23.

In a group of 12 people there are 7 women and 5 men.

- a\) How many 5-person teams can be formed that contain 2 women and 3 men?
- b\) How many 5-person teams can be formed that contain at least 1 man?
- c\) How many 5-person teams can be formed that contain at most 1 man?

#### 25.

An urn contains 27 balls of two colours. It is known that among any 13 balls taken from the urn there is at least one black ball, and among any 16 balls there is at least one white ball. How many white balls are in the urn?

#### 25. (second exercise with this number)

How many triangles are there in the picture?

![[v2ex04b_p12_triangle-lines.svg|380]]

#### Distributing chocolates (unnumbered)

- In how many ways can 20 *identical* chocolates be distributed among three children?
- In how many ways can 20 *identical* chocolates be distributed among four children so that each child receives exactly 5 chocolates?
- In how many ways can 20 *different* chocolates be distributed among four children so that each child receives exactly 5 chocolates?
- In how many ways can 20 *identical* chocolates be distributed among four children?
- In how many ways can 20 *identical* chocolates be distributed among four children so that each child receives at least one chocolate?

### Partitions of a set and combinations with repetition (*Podziały zbioru & kombinacje z powtórzeniami*)

#### 1.

Pola is to choose six cookies for her plate from a table that holds only chocolate, oatmeal and nut cookies. There are at least six cookies of each of these three kinds on the table. How many different sets of six cookies can Pola choose?

#### 2.

How many solutions (in non-negative integers, *całkowite liczby nieujemne*) does the following Diophantine equation (*równanie diofantyczne*) have:

$$
x_1 + x_2 + x_3 + x_4 + x_5 = 13
$$

- a\) if every $x_i \geq 0$?
- b\) if every $x_i \geq 1$? If one $x_i \geq 1$?
- c\) if one $x_i \geq 5$?
- d\) if three of them, $x_i, x_j, x_k \geq 2$?

#### 3.

Twelve identical letters are to be dropped into four different post boxes.

\(a) In how many ways can this be done?

\(b) How many ways are possible if each of the boxes must receive at least two letters?

#### 4.

How many different mixes of 10 sweets can be obtained if we have 4 kinds of sweets available in unlimited quantities?

#### 5. (Nice question: Homework)

\(a) In how many ways can 14 objects be placed in 3 boxes so that one of the boxes contains at least 8 objects? *Teacher's answer:* $\binom{8}{2} \cdot 3 = 84$

\(b) In how many ways can 14 objects be placed in 3 boxes so that none of the boxes contains more than 7 objects? (Hint: the answer to part (a) may be useful.) *Teacher's answer:* $\binom{16}{2} - 84 = 36$

\(c) How many numbers between 0 and 999 have digit sum equal to 20? (Hint: each of the digits must be at least 2. The strategy from part (b) can be used.)

#### 6.

We have 6 identical balls and 6 (different) boxes numbered from 1 to 6. In how many ways can these 6 balls be distributed among these boxes? We assume that boxes may be empty.

#### 7.

For his birthday, Grześ is preparing parcels with toys for his friends. If the toy shop sells only 4 kinds of toys and Grześ intends to give away 6 parcels, with one toy in each parcel, how many different combinations (*kombinacje*) of packed toys can he prepare?

#### 8.

We roll four dice at the same time. How many different sets of numbers can we obtain? (Note: in the previous exercise the sequences $(2,5,5,5)$ and $(5,5,2,5)$ are different; here we have the same set of numbers: one "two" and three "fives".)

#### 9\*. Homework.

How many (i) binary and (ii) ternary sequences of length 200 contain exactly 100 zeros in 7 runs (*serie*)? A run of zeros is a block of zeros that is not preceded by a zero and not followed by a zero.

### Partitions of sets (*Podziały zbiorów*)

#### 1.

How many (a) ordered partitions (*podziały uporządkowane*) and (b) unordered partitions (*podziały nieuporządkowane*) are there of a set with $2n$ elements into two sets of $n$ elements each?

*Teacher's answer:*

$$
\text{(a)}\ \binom{2n}{n} = \frac{(2n)!}{n!\,n!} \qquad\qquad \text{(b)}\ \frac{\binom{2n}{n}}{2!} = \frac{(2n)!}{n!\,n!\,2!}
$$

#### 2.

In how many ways can 4 disjoint committees (*rozłączne komisje*, for different matters) be formed from people chosen from a group of 15, if two of them must have 3 members, one must have 5 members, and one must have 4 members?

*Teacher's answer:*

$$
\frac{15!}{3!\,3!\,5!\,4!}
$$

The ordering here comes from the fact that we have 4 different committees for which the order matters. For example, each committee is responsible for something different, e.g. Committee 1 (for student affairs), Committee 2 (for ...), Committee 3 (for ...), Committee 4 (for ...), where the place in the order defines the role of the committee, i.e. $(a, b, c, d)$.

#### 3.

16 teams take part in a tournament. In how many ways can these teams be put together into 8 pairs?

*Teacher's answer:*

$$
\frac{15!}{8!\,(2!)^8}
$$

Here the pairings are naturally modelled by unordered pairs (*pary nieuporządkowane*), i.e. $\{d_5, d_{12}\}$.

#### 4.

How many different signals can be formed by placing next to each other, in a vertical column, nine flags, of which 3 are white, 2 are red and 4 are blue?

#### 22.

3 committees consisting of 3, 4 and 5 people respectively are to be chosen from a group of 15 people.

\(a) How many such sets of committees can be formed if no person may work on more than one committee? *Teacher's answer:* $\binom{15}{3}\binom{12}{4}\binom{8}{5}$

\(b) How many such sets of committees can be formed if there are no restrictions? *Teacher's answer:* $\binom{15}{3}\binom{15}{4}\binom{15}{5}$

#### 23.

How many 10-person committees with 3-person subcommittees can be formed from a group of 20 people?

#### 24\*\*.

How many binary sequences of length $n$ are there in which exactly $k$ ones appear, such that no two ones stand next to each other? (We assume there are more zeros than ones.) This is analogous to the previous exercise (with the apples and pears), a generalisation of it.

#### 25\*\*.

Compute how many seven-digit natural numbers there are whose decimal notation contains exactly three digits 1 and exactly two digits 2. (Hint: consider 3 main cases.)

### The pigeonhole principle (*Zasada szufladkowa Dirichleta*)

#### 4.

Show that among any 11 natural numbers there are two whose units digits are equal.

#### 6.

Vera has 5 kinds of socks in her wardrobe: 10 white socks, 10 black socks, 10 yellow socks, 10 blue socks and 10 red socks.

a\) How many socks must Vera take out of the wardrobe to be guaranteed one pair of socks of any colour?

b\) How many socks must she take out to guarantee two socks of different colours?

c\) How many socks must Vera take out to guarantee two pairs of different colours? For example WW and BB, or YY and RR, etc.

d\) Two pairs of any colours, different or the same, e.g. WW and BB, or WW and WW, etc.

*Teacher's answer:* a) 6, b) 11, c) 15, d) 8

#### 6. (second exercise with this number)

35 crates with 4 different varieties of apples were delivered to a shop. Each crate contained apples of one variety only. Is there, in this delivery, a set of nine crates of apples of the same variety? (Hint: the pigeonhole principle.)

#### 7. (Homework)

Let $A$ be a subset of the set $\{1, 2, 3, \ldots, 149, 150\}$ consisting of 25 numbers. Show that there is a pair of 2-element subsets of $A$ having the same sum (for example, the pairs $\{3, 89\}$ and $\{41, 51\}$ have the same sum, namely 92).

#### 8.

The set $\{1, 2, 3, \ldots, 100\}$ is given. Is it true that if we choose any 6 numbers from this range, then at least one of the pairs always gives a difference divisible by 5? Justify your answer.

#### 9.

Let $n_1, n_2, n_3$ be distinct positive integers. Show that at least one of the numbers $n_1$, $n_2$, $n_3$, $n_1 + n_2$, $n_2 + n_3$ or $n_1 + n_2 + n_3$ is divisible by 3.

#### 10.

Five integers are chosen at random from $\{1, 2, \ldots, 2023\}$. What is the probability (*prawdopodobieństwo*) that two of the chosen numbers give a difference divisible by 4? (Hint: the pigeonhole principle, and properties of the equivalence classes of congruence mod $n$, *klasy abstrakcji kongruencji mod n*.)

#### 8.1.

Is there a graph with $n$ vertices (*wierzchołki*) in which every vertex has a different degree (*stopień*)?

#### 8.

Prove that in a group of 2024 people at least 2 people have the same number of acquaintances (*znajomi*) (person A knows person B if and only if person B knows person A).

*Teacher's solution:* Questions 8 and 8.1 are essentially the same. We use the pigeonhole principle. We express the solution in the language of simple graphs (*grafy proste*). We have $n$ vertices. Note that the largest possible degree is $n - 1$. Moreover, if this graph has a vertex of that degree, then at the same time there cannot be a vertex of degree 0. So we have $n$ vertices but only $n - 1$ possible degrees, i.e. $1, 2, \ldots, n - 1$. Hence it follows from the pigeonhole principle that at least 2 vertices have the same degree.

#### 9\*.

The party acquaintance problem (*problem znajomych na imprezie*). How many people must be at a party to guarantee that 3 of them all know each other or 3 of them all do not know each other?

#### 10.

With 82 crayons (in 9 colours?), can one always choose a set of 10 crayons of the same colour or of all different colours?

#### 11.

Prove that in a set of 30 crayons in the colours red, green, blue and orange there must be at least 10 red, or 8 green, or 8 blue, or 7 orange crayons. *Teacher's hint:* let us try to count what we get if we choose an arrangement that minimally fails the condition.

#### 12.

Socks again! 😊 A drawer holds four socks of each of the 7 colours of the rainbow (ROYGBIV). How many socks must we take out to be sure that we have taken four of the same colour?

#### 13. (pasted from another source)

Let $n_1$, $n_2$ and $n_3$ be distinct positive integers. Show that at least one of the numbers $n_1$, $n_2$, $n_3$, $n_1 + n_2$, $n_2 + n_3$ or $n_1 + n_2 + n_3$ is divisible by 3. *Hint:* using the function $f = \mathrm{MOD}\ 3$, map the set $\{n_1,\ n_1 + n_2,\ n_1 + n_2 + n_3\}$ into $\mathbb{Z}_3$.

#### 13.

The set $S = \{3, 4, 5, 6, 7, 8, 9, 10, 11, 12\}$ is given. Suppose 6 numbers are chosen from $S$. Must there be a pair among the chosen numbers whose sum is 15?

#### 15.

At a certain university a group has 40 students. It is known that everyone in this group is in the age range 17 to 34 inclusive. You want to bet that the class contains at least $n$ students of the same age. What is the largest value of $n$ that guarantees winning the bet?

#### 16.

Let $a_1, a_2, a_3, \ldots, a_n$ be a sequence of $n$ integers, none of which is divisible by $n$. Prove that there exist $a_i, a_k$ with $i \neq k$ such that $a_i - a_k$ is divisible by $n$.

*Note from the teacher (originally in English):* These two examples could be used in the lecture.

#### 12\*. (originally in English)

\(a) Suppose $a_1, a_2, \ldots, a_n$ is a sequence of $n$ integers none of which is divisible by $n$. Show that at least one of the differences $a_i - a_j$ (for $i \neq j$) must be divisible by $n$.

*Teacher's answer:* All integers can be partitioned into $n$ mod-$n$ equivalence classes. If the set does not contain integers of the form $kn$ (for some integer $k$), then we are only considering (at most) the $n - 1$ remaining mod-$n$ equivalence classes. So in a worst case scenario we can choose $n - 1$ integers, one from each of the $n - 1$ equivalence classes, and we have one more to choose, which will have to be from one of those classes, hence congruent to one of them mod $n$. QED

\(b) (VERY NICE) Show that every finite sequence $\{x_n\}$: $x_1, x_2, \ldots, x_n$ of $n$ integers has a consecutive subsequence $x_{i+1}, x_{i+2}, \ldots, x_j$ whose sum is divisible by $n$. (For instance, the sequence 3, 4, 17, 7, 16 has the consecutive subsequence 17, 7, 16 whose sum is divisible by 5.) The answer is a corollary of the answer to (a).

*Teacher's proof:* We have two main cases.

Case 1: For each $k = 1, 2, 3, \ldots, n$ let $a_k = x_1 + x_2 + \ldots + x_k$. If for some $k$ the sum $a_k$ is divisible by $n$, then we are done, since the answer is just the subsequence $x_1, x_2, \ldots, x_k$.

Case 2: If no such sum is divisible by $n$, then we have $n$ numbers (partial sums) distributed among $n - 1$ equivalence classes mod $n$ (because in case 2 we exclude the equivalence class $[0]$). That is, we have the following $n$ numbers:

$$
a_1, \quad a_1 + a_2, \quad a_1 + a_2 + a_3, \quad \ldots, \quad a_1 + a_2 + a_3 + \ldots + a_n
$$

By the pigeonhole principle at least two of those sums must be congruent mod $n$, which means that their difference is divisible by $n$, and this gives us the desired subsequence. For instance, let $j, k$ be such that $j \leq k$ and $a_j$ and $a_k$ are congruent mod $n$; then $a_k - a_j$ is divisible by $n$, and $a_k - a_j$ is the sum of a consecutive block of $\{x_n\}$. QED

### Additional harder combinatorics exercises (*dodatkowe trudniejsze zadania z kombinatoryki*)

1. How many four-digit natural numbers are there in which no two of the digits 1, 3, 5, 7, 9 stand next to each other?
2. How many (i) binary and (ii) ternary sequences of length 200 contain exactly 100 zeros in 7 runs? A run of zeros is a block of zeros that is not preceded by a zero and not followed by a zero.
3. How many 10-digit natural numbers have digit sum equal to 6?
4. A set $A$ has the property that by removing one or two elements from it one can form 190 different sets. How many elements does the set $A$ have?
5. How many nine-digit numbers are there in which the sum of every three consecutive digits equals 10?
6. How many five-digit strings are there whose decimal notation consists of three different digits?
7. How many five-digit natural numbers are there whose decimal notation consists of three different digits?
8. An urn contains 27 balls of two colours. It is known that among any 13 balls taken from the urn there is at least one black ball, and among any 16 balls there is at least one white ball. How many white balls are in the urn?
9. Compute how many nine-digit even natural numbers there are in whose notation each of the digits 5 and 3 appears exactly 3 times.
10. Compute how many six-digit numbers there are whose notation contains no zero, but contains two nines and one six, and whose digits add up to 30.
11. How many permutations of the set $\{a, A, b, B, c, C, d, D\}$ are there in which each lowercase letter stands before its uppercase letter (not necessarily next to it), e.g. acdDbBAC?
12. In how many ways can six numbered balls be placed in five numbered drawers so that every drawer contains at least one ball?

(The numbering 1 to 12 in this last section was added in the translation; the sheet lists these exercises without numbers.)

<div style="break-before: page"></div>

## 5. Relations (*Relacje*)

> **Notes on the original layout:** the exercise numbers are kept exactly as on the sheet, even where they are out of order or repeated (for example, Exercise 13* appears twice, and the section on equivalence relations starts at 4.1). Exercise 2.1 refers to "Exercise 2", which does not appear in this chapter; most likely Exercise 1 is meant. Exercises that the teacher printed entirely in red are marked **(red)**; phrases printed in red inside an exercise (usually the definition of the relation) are set in bold.

- Definition of a binary relation (*definicja relacji binarnej*)
- Reflexivity (*zwrotność*), irreflexivity (*przeciwzwrotność*), symmetry (*symetria*), antisymmetry (*antysymetria*), and transitivity (*przechodniość*)
- Transitive closures (*domknięcia przechodnie*), etc.
- Equivalence relations (*relacja równoważności*)

#### Exercise 1

For the following binary relations, defined on the set $A = \{0, 1, 2, 3\}$, write each relation as a set of ordered pairs (*pary uporządkowane*) and determine which of the properties (*własności*) (**reflexivity, irreflexivity, symmetry, antisymmetry, transitivity**) these relations satisfy:

a\) $(m, n) \in R$ if $m + n = 3$

b\) $(m, n) \in R$ if $m - n$ is an even number (*liczba parzysta*).

c\) $(m, n) \in R : m + n \in A$

d\) $(m, n) \in R : mn = m$

e\) $(m, n) \in R : m = \max\{n, 1\}$

#### Exercise 2.1

Give the transitive closures of all the relations in Exercise 2.

#### Exercise 3

Let $A$ be a nonempty set. Describe all the properties (reflexivity, irreflexivity, ..., etc.) satisfied by the following relations:

a\) The empty relation (*relacja pusta*) $R = \emptyset$ defined on the set $A$

b\) The full relation (*relacja pełna*), i.e. $R = A \times A$

#### Exercise 4

\(i) Is an antisymmetric relation irreflexive?

\(ii) Can a symmetric relation be antisymmetric?

\(iii) Is a symmetric and reflexive relation transitive?

\(iv) Is a symmetric relation transitive?

#### Exercise 13*

Let $A$ be a nonempty set of cardinality (*moc*) $n$. How many possible (i) reflexive (irreflexive), (ii) symmetric, (iii) antisymmetric relations can be defined on $A$? (Hint: for the counting it may help to consider the adjacency matrix (*macierz sąsiedztwa*) representation.)

### 5.1. Equivalence Relations (*Relacje równoważności*)

#### Exercise 4.1

A binary relation is defined on the set $\{0,1\}^3$ such that $(a, b) \in R$ if **$a$ and $b$ differ by a symbol in exactly one position**, e.g. $(001, 011) \in R$. What properties does $R$ have? That is, determine whether $R$ is (i) reflexive, (ii) irreflexive, (iii) symmetric, (iv) antisymmetric, (v) transitive, and (vi) whether $R$ is an equivalence relation (*relacja równoważności*). If it is an equivalence relation, describe its equivalence classes (*klasy abstrakcji*).

#### Exercise 4.2

A binary relation is defined on the set $\{0,1\}^3$ such that $(a, b) \in R$ if **the number of ones in $a$ and in $b$ is equal**, e.g. $(101, 011) \in R$. What properties does $R$ have? That is, determine whether $R$ is (i) reflexive, (ii) irreflexive, (iii) symmetric, (iv) antisymmetric, (v) transitive, and (vi) whether $R$ is an equivalence relation. If it is an equivalence relation, describe its equivalence classes.

#### Exercise 4.3

A binary relation is defined on the set $\{0,1\}^4$ such that $(a, b) \in R$ if **the difference between the numbers of ones in $a$ and in $b$ is divisible by 3**, e.g. $(0010, 1111) \in R$, $(0000, 1011) \in R$. What properties does $R$ have? That is, determine (and justify with a simple argument) whether $R$ is (i) reflexive, (ii) irreflexive, (iii) symmetric, (iv) antisymmetric, (v) transitive, and (vi) whether $R$ is an equivalence relation. If it is an equivalence relation, describe its equivalence classes.

#### Exercise 4.4

A binary relation is defined on the set $\{0,1\}^4$ such that $(a, b) \in R$ if **the difference between the numbers of ones in $a$ and in $b$ is divisible by 2**, e.g. $(1010, 1111) \in R$, $(0001, 1011) \in R$. What properties does $R$ have? That is, determine (and justify with a simple argument) whether $R$ is (i) reflexive, (ii) irreflexive, (iii) symmetric, (iv) antisymmetric, (v) transitive, and (vi) whether $R$ is an equivalence relation. If it is an equivalence relation, describe its equivalence classes.

#### Exercise 5

A relation $R$ on the set of integers is defined as follows: $(n, m) \in R$ if $nm \geq 0$. What properties does $R$ have? That is, determine whether $R$ is (i) reflexive, (ii) irreflexive, (iii) symmetric, (iv) antisymmetric, (v) transitive, and (vi) whether $R$ is an equivalence relation.

#### Exercise 6

Is the following relation an equivalence relation (that is, reflexive, symmetric, and transitive)? The relation $\boldsymbol{R(a, b)}$, defined on the set of all people, means that $\boldsymbol{a}$ and $\boldsymbol{b}$ have **a common parent**. Justify your answer.

#### Exercise 6.1

Is the following relation an equivalence relation? The relation $\boldsymbol{R(a, b)}$, defined on the set of all people, means that $\boldsymbol{a}$ and $\boldsymbol{b}$ have **the same parents** (they are siblings). If $\boldsymbol{R}$ is an equivalence relation, describe its equivalence classes.

#### Exercise 7

Given the relation

$$
E = \{(a,a), (b,b), (c,c), (d,d), (e,e), (a,b), (b,a), (c,d), (d,c), (d,e), (e,d), (c,e), (e,c)\}
$$

on the set $A = \{a, b, c, d, e\}$. Check whether it is an equivalence relation. If it is, give the equivalence classes of $E$.

#### Exercise 8

Let $X$ be an arbitrary $n$-element set. A relation $R$ on $\wp(X)$ is defined as follows: for any $A \subseteq X$ and $B \subseteq X$, $(A, B) \in R$ if $|A| = |B|$ (if they have the same number of elements). Determine whether $R$ is an equivalence relation. If it is an equivalence relation, describe the equivalence classes of $R$.

#### Exercise 8.1

Let $X$ be the set of all nonempty subsets of the set $\{1, 2, 3\}$:

$$
X = \big\{\{1\}, \{2\}, \{3\}, \{1,2\}, \{1,3\}, \{2,3\}, \{1,2,3\}\big\}
$$

Define a relation $R$ on the set $X$ as follows: $(A, B) \in R$ if, for all $A, B \in X$, $A$ and $B$ have the same smallest element. Check whether $R$ is an equivalence relation. If so, list the equivalence classes of $R$.

#### Exercise 12.3

A binary relation $R$ is defined on the set of integers $\mathbb{Z}$ as follows: $(m, n) \in R$ if $5 \mid (m^2 - n^2)$, that is, if 5 divides (without remainder) the difference of $m^2$ and $n^2$. Check that $R$ is an equivalence relation and describe its equivalence classes.

#### Exercise 10 (red)

How many equivalence relations are there on the set $\{0, 1, 2, 3\}$? Hint: count the unordered partitions (*podziały nieuporządkowane*). Why does this solve the problem?

*(The teacher's answer, printed in grey:)* $1111 = 1$, $112 = 6$, $22 = 3$, $31 = 4$, so 15 relations.

#### Exercise 11

Given the relation $R \subseteq \mathbb{N}^2 \times \mathbb{N}^2$: $\big((k, l), (m, n)\big) \in R$ if $k + n = l + m$. Check that $R$ is an equivalence relation and describe its equivalence classes.

#### Exercise 12

A binary relation $R$ is defined on the set $A = \{-4, -3, -2, -1, 0, 1, 2, 3, 4\}$ as follows: $(m, n) \in R$ if $3 \mid (m - n)$, that is, if 3 divides (without remainder) the difference of $m$ and $n$. Check that $R$ is an equivalence relation and describe its equivalence classes.

#### Exercise 12.1 (red)

A binary relation $R$ is defined on the set $A = \{-7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7\}$ as follows: $(m, n) \in R$ if $5 \mid (m - n)$, that is, if 5 divides (without remainder) the difference of $m$ and $n$. Check that $R$ is an equivalence relation and describe its equivalence classes.

#### Exercise 12.2

A binary relation $R$ is defined on the set of integers $\mathbb{Z}$ as follows: $(m, n) \in R$ if $5 \mid (m - n)$, that is, if 5 divides (without remainder) the difference of $m$ and $n$. Check that $R$ is an equivalence relation and describe its equivalence classes.

#### Exercise 13*

Let $A$ be a nonempty set of cardinality $n$. How many possible (i) reflexive (irreflexive), (ii) symmetric, (iii) antisymmetric relations can be defined on $A$? (Hint: for the counting it may help to consider the adjacency matrix representation.)

#### Exercise 14.1

Let $R$ be a Euclidean (*euklidesowa*) binary relation on a set $X$. Show that for any $x \in X$ the relation $R$, considered on the set $R^{+}[x]$, that is, on the image (*obraz*) of $x$ under the transitive closure (*przechodnie domknięcie*) of $R$, is serial (*seryjna*).

#### Exercise 14.2

Let $R$ be a Euclidean binary relation on a set $X$. Show that for any $x \in X$ the relation $R$, considered on the set $R^{+}[x]$, that is, on the image of $x$ under the transitive closure of $R$, is universal (*uniwersalna*).

#### Exercise 14

The **relation induced by a language** $L \subseteq \Sigma^*$ is the relation $R_L \subseteq \Sigma^* \times \Sigma^*$ (where $\Sigma$ is a finite nonempty alphabet of symbols) such that

$$
(\forall u, v \in \Sigma^*)\ \big(u\, R_L\, v \iff ((\forall z \in \Sigma^*)\ (uz \in L \iff vz \in L))\big)
$$

The relation $R_L$ is an equivalence relation. Give the equivalence classes of the relation $R_L$ induced by the language $L$ and determine the index (the number of equivalence classes) of the relation $R_L$.

\(a) $L = \{\, 0^m 1 0^k \mid k \geq 1,\ m \geq 1 \,\}$

\(b) $L = \{\, 0 1^k 0^m \mid k \geq 1,\ m \geq 1 \,\}$

\(c) $L = \{\, 0^k 1^m 0 \mid k \geq 1,\ m \geq 1 \,\}$

\(d) $L = \{\, 0, 1, 10, 11, 100, 101, 110, 111, 1000, \dots \,\}$ ($L$ is the set of binary numbers without leading zeros)

\(e) $L = \{\, w \in \{0,1\}^* \mid$ the number of symbols $1$ in the word $w$ is even and the number of symbols $0$ in the word $w$ is even $\,\}$

\(f) $L = \{\, 0, 1, 01, 10, 010, 101, 0101, 1010, 01010, 10101, \dots \,\}$

\(g) $L = \{\, 0^n 2 0 1^m 0 \mid n \geq 0,\ m \geq 0 \,\} \cup \{\, 0^n 2 1 0^m 1 \mid n \geq 0,\ m \geq 0 \,\}$

\(h) $L = \{\, a^m b^n \mid 100 \geq m \geq n \geq 1 \,\}$

### Answers to selected exercises (*Odpowiedzi do wybranych zadań*)

*(This section is the teacher's. The heading "Exercise 9\*" refers to the counting exercise printed above as Exercise 13\*.)*

#### Exercise 9*

$$
\text{(i)}\ 2^{n^2 - n} \qquad\qquad \text{(ii)}\ 2^n\, 2^{\frac{n^2 - n}{2}} = 2^{\frac{n^2 + n}{2}} \qquad\qquad \text{(iii)}\ 2^n\, 3^{\binom{n}{2}}
$$

**Justification of reflexivity, irreflexivity, and symmetry** can be illustrated on the adjacency matrix. Namely, we count all square binary matrices with $n$ rows and columns that satisfy the restrictions imposed by the type of relation.

**Justification of the count of antisymmetric relations** needs an explanation. On a set of cardinality $n$ there are $\binom{n}{2}$ possible pairs of antisymmetric elements, i.e. either $(x, y)$ is in the relation, or $(y, x)$ is, or neither pair is. To count this, imagine a ternary sequence (e.g. 012...) of length $\binom{n}{2}$. We interpret it in the natural way: under each unordered pair $\{y, x\}$ we have 0, 1, or 2, where 0 means that there is no relation between these elements, 1 means that the relation goes in one direction, and 2 that it goes in the other. So we must count all such sequences, which gives $3^{\binom{n}{2}}$. Reflexivity is independent of antisymmetry, so it is enough to multiply the result by $2^n$, since that is the number of possible combinations of reflexivity on the $n$ elements.

<div style="break-before: page"></div>

## 6. Asymptotics and computational complexity (of algorithms) (*Asymptotyka i złożoność obliczeniowa algorytmów*)

> **Notes on the original layout:** the lines listing which functions belong to which class (printed in red on the sheet) are the teacher's answers to the classification task; they are kept in place, between the exercises, as on the sheet. The last exercise on the sheet has no number and repeats Exercise 11; it is kept as printed.

### Exercise 1

Show that $1 + 2 + 3 + \dots + n$ belongs to the class (*klasa*) $\Theta(n^2)$.

### Classification task

**Let the functions below belong to $\mathbb{R}_{\geq 0}^{\mathbb{N}}$.** Determine the membership of the functions below with respect to the following computational complexity classes (*klasy złożoności obliczeniowej*): $O(n)$, $o(n)$, $\Theta(n)$, $\Omega(n^2)$, $\omega(n^2)$.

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

Show that $3n - 2 \in O(n)$ by (i) the method for polynomials (*metoda dla wielomianów*, from the definition), (ii) the limit method (*metoda granic*).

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

<div style="break-before: page"></div>

## 7. Graphs (*Grafy*)

> **Notes on the original layout:** the sheet mixes several numbering sequences (some numbers repeat, e.g. exercise 9 appears twice, and a few short blocks are numbered 1, 2, 3 again); the teacher's numbering is kept exactly as printed. Polish *droga* is translated as **walk** (a sequence of consecutive edges; vertices and edges may repeat) and *droga prosta* as **simple path**; in this sheet a simple path is a walk whose edges are all different (see Exercise 13(c)). Some pages contain the teacher's hints or answers (often in light grey or in colour); they are marked as **Teacher's hint** or **Teacher's answer**.

### Exercise 1

Draw the graph $G$ whose vertex set (*zbiór wierzchołków*) is $V(G) = \{v_1, v_2, v_3, v_4\}$ and whose adjacency matrix (*macierz sąsiedztwa*) is given below.

| $M$ | $v_1$ | $v_2$ | $v_3$ | $v_4$ |
|---|---|---|---|---|
| $v_1$ | 1 | 1 | 1 | 3 |
| $v_2$ | 1 | 0 | 2 | 0 |
| $v_3$ | 1 | 2 | 2 | 0 |
| $v_4$ | 3 | 0 | 0 | 0 |

(The matrix is handwritten in the sheet. The entry $2$ in row $v_2$, column $v_3$ is circled, with the note: *"number of edges from $v_2$ to $v_3$"*.)

### Exercise 2

Draw the graph $G$ which is a **directed** graph (*graf skierowany*) with vertex set $V(G) = \{v_1, v_2, v_3, v_4\}$ and edge set (*zbiór krawędzi*) given by the adjacency relation (*relacja sąsiedztwa*)

$$
E(G) = R = \{(v_1, v_1), (v_2, v_2), (v_1, v_2), (v_2, v_1), (v_2, v_3), (v_3, v_4)\}.
$$

### Exercise 3

Graphs 1 and 2 are given below. Give a formal representation (*formalna reprezentacja*) of these graphs, specifying the vertex set $V(G)$, the edge set $E(G)$, and the table of the function $f$ that assigns to each edge its endpoints.

Also give the adjacency matrices of these graphs.

![[v2ex07_p23_graphs-1-and-2.svg|460]]

### The handshake theorem (*twierdzenie o uściskach dłoni*) & the number of walks (*drogi*) of a given length between vertices

### Exercise 4

Draw a graph with the given properties, or prove that no such graph exists.

\(a) A graph with 4 vertices (*wierzchołki*) of degrees (*stopnie*) $1, 1, 3, 3$.

\(b) A graph with 4 vertices of degrees $1, 1, 2, 3$.

### Exercise 5

\(a) Draw all five regular graphs (*grafy regularne*) on four vertices, each vertex of degree $2$.

\(b) Draw all regular graphs on four vertices, each vertex of degree $3$, with no loops (*pętle*) and no multiple edges (*krawędzie wielokrotne*).

\(c) Draw all regular graphs on five vertices, each vertex of degree $3$.

### Exercise 6

An undirected (*nieskierowany*) $6$-regular graph $G$ has $27$ edges (*krawędzie*). How many vertices does $G$ have?

### Exercise 7

A graph $G$ has vertices of degrees $0, 2, 2, 3$ and $9$. How many edges does $G$ have?

### Exercise 8

Is it possible that in a group of $15$ people every person has exactly $5$ friends within the group? (We assume that friendship is a symmetric relation (*relacja symetryczna*): if $x$ is a friend of $y$, then $y$ is a friend of $x$.) Justify your answer.

### Exercise 9

\(a) A graph with $21$ edges has $7$ vertices of degree $1$, $3$ vertices of degree $2$, $7$ vertices of degree $3$, and the remaining vertices have degree $4$. How many vertices does it have?

\(b) What would the answer to (a) be if the graph also had $6$ vertices of degree $0$?

### Exercise 8.1

Suppose that all vertices of a graph $G$ have degree $p$, where $p$ is an odd number. Show that the number of edges of $G$ is a multiple of $p$.

### Exercise 8.2

Pola won a discount on British Airways flights from Warsaw to New York, on the condition that her journey consists of **5 direct flights** between any of the cities. In how many ways can Pola fly from Warsaw to New York using the British Airways discount? (Below is a diagram of all the connections between the cities covered by the discount; each line is one direct flight.)

![[v2ex07_p24_flight-network.svg|620]]

### Exercise 9 (repeated in the sheet)

\(a) A graph with $21$ edges has $7$ vertices of degree $1$, $3$ vertices of degree $2$, $7$ vertices of degree $3$, and the remaining vertices have degree $4$. How many vertices does it have?

\(b) What would the answer to (a) be if the graph also had $6$ vertices of degree $0$?

### Exercise 9.1

In a group of $5$ people $\{$Ania, Bartek, Czarek, Dagmara, Emilia$\}$, Ania knows $3$ people, Bartek knows everybody, and Czarek and Dagmara know two people each.

\(a) How many people can Emilia know? And how many must she know?

\(b) Draw a graph representing one of the possibilities from (a).

\(c) Based on the answer to (b), draw a graph representing the relation of *not knowing* each other (*relacja nieznajomości*).

### Complete graphs, cycles, walks, simple paths (*Grafy pełne, cykle, drogi, drogi proste*)

### Exercise 10

(An example for the mock test, *przykład do kolokwium próbnego*.) Prove that for $n > 0$ the number of edges of $K_n$ equals $\dfrac{n(n-1)}{2}$.

> **Teacher's answer (in the sheet):** We have three proofs.
>
> 1. As the solution of the recurrence $\kappa_1 = 0$, $\kappa_n = \kappa_{n-1} + n - 1$.
> 2. $\binom{n}{2}$: realising that every edge is a $2$-element subset of an $n$-element set.
> 3. A proof by induction. We assume that the formula holds for $n - 1$, i.e. $\frac{(n-1)(n-2)}{2}$. We build $K_n$ from $K_{n-1}$ as follows: we add the $n$-th vertex to the $n - 1$ vertices. This extra vertex must be joined by an edge to each of the remaining $n - 1$ vertices, so in total there will be $\frac{(n-1)(n-2)}{2} + n - 1$ vertices, which gives $\frac{n(n-1)}{2}$. (This proof is similar to the argument justifying the recursive formula.)

### Exercise 11

How many subgraphs isomorphic (*podgrafy izomorficzne*) to $K_5$ does the graph $K_9$ contain? And how many subgraphs isomorphic to $K_i$ does the graph $K_n$ contain, for $n \ge i$?

### Exercise 12

Consider the complete graph (*graf pełny*) $K_n$, where $n > 2$.

\(a) Find the number of cycles (*cykle*) of length $n$ in $G$.

\(b) How many cycles are there altogether in the complete graph on $5$ vertices?

### Exercise 13

Consider $K_n$, where $n > 3$.

\(a) Find the number of walks of length $3$.

\(b) Find the number of walks of length $3$ in which no vertex is repeated.

\(c) Find the number of simple paths (*drogi proste*) of length $3$, i.e. walks made of distinct edges.

### Exercise 13.1

The *girth* (*obwód*) of a graph is the length of the shortest cycle in that graph.

Determine the girths of the graphs $K_9$, $K_{5,7}$, $Q_5$.

### Exercise 14

Consider the complete graph $K_8$ with vertices $v_1, v_2, \dots, v_8$.

\(a) How many subgraphs of $K_8$ are isomorphic to $K_5$?

\(b) How many simple paths are there leading from vertex $v_1$ to vertex $v_2$ that have three or fewer edges?

\(c) How many simple paths with three or fewer edges are there altogether in $K_8$?

### Exercises on $K_{n,m}$ (numbered 1 to 3 in the sheet)

1. How many cycles of length $4$ are there in the complete bipartite graph (*pełny graf dwudzielny*) $K_{n,m}$, where $n, m \ge 2$?

   > **Teacher's answer (very faint in the sheet):** $\binom{n}{2}\binom{m}{2}$.

2. What is the maximum length of a cycle in the complete bipartite graph $K_{n,m}$, where $n, m \ge 2$?

3\*. How many cycles of maximum length are there in $K_{n,m}$, where $n, m \ge 2$?

### Exercise 15

Is the following theorem true: *if a graph has at least as many edges as vertices, then it contains a cycle*?

### Exercise 16\*

\(a) Show that there are exactly $2^{\binom{n}{2}}$ labelled simple graphs (*oznaczone grafy proste*) on $n$ vertices.

> **Teacher's hint (in light grey, written in English in the sheet):** Consider a set of $n$ vertices. Now consider each unordered pair of vertices $\{u, v\}$ denoting an edge between those vertices. There are $\binom{n}{2}$ such edges, as in the complete graph, and every set of those pairs denotes a graph with the edges corresponding to each pair in the set. There are $\wp\left(\binom{n}{2}\right)$ subsets of such edges, each corresponding to a simple (not necessarily connected) graph with $n$ vertices. The size of the set $\wp\left(\binom{n}{2}\right)$ is $2^{\binom{n}{2}}$.

\(b) How many of these graphs have exactly $m$ edges?

> **Teacher's answer (in light grey):** $\displaystyle\binom{\binom{n}{2}}{m}$.

### Exercise 17\*

A simple graph that is isomorphic to its complement (*dopełnienie*) is called *self-complementary* (*samodopełniający*). Prove that if $G$ is self-complementary, then $G$ has $4k$ or $4k + 1$ vertices, where $k$ is an integer.

### Exercise 18\*

If $G$ is a simple graph with at least two vertices, prove that $G$ must contain at least two vertices of the same degree.

> **Teacher's answer (in light grey):** We use the pigeonhole principle. We express the solution in the language of simple graphs. We have $n$ vertices. Note that the largest possible degree is $n - 1$. Moreover, if there is a vertex of this degree in the graph, then at the same time there cannot be a vertex of degree $0$. So we have $n$ vertices but only $n - 1$ possible degrees, i.e. $1, 2, \dots, n - 1$. Hence, by the pigeonhole principle, at least $2$ vertices will have the same degree.

### Euler graphs, Hamiltonian graphs, bipartite graphs, cubes (*Grafy eulerowskie, hamiltonowskie, grafy dwudzielne, kostki*)

### Exercise 2 (printed in blue in the sheet)

\(i) Draw a graph on $6$ vertices with the following vertex degree sequence (*sekwencja stopni wierzchołków*): $(3, 3, 5, 5, 5, 5)$. Is there a simple graph with these degrees?

\(ii) How do the answers to (i) change if the vertex degree sequence is $(2, 3, 3, 4, 5, 5)$?

### Exercise 9

Is the cube (*kostka*, hypercube graph) $Q_k$ a regular graph (*graf regularny*)? If so, of what degree? How many edges does it have?

> **Teacher's answer (in light grey):** it has $2^k$ vertices and $k\,2^{k-1}$ edges, and it is regular of degree $k$.

### Exercise 10

Give an example (if one exists) of each of the following:

\(i) a bipartite graph (*graf dwudzielny*) that is regular of degree $5$;

\(ii) a bipartite Platonic graph (*graf platoński*);

\(iii) a $3$-regular graph with $11$ vertices;

\(iv) a graph (other than $K_4$, $K_{4,4}$ or $Q_4$) that is regular of degree $4$.

### Exercise 11

Prove that if $G$ is a bipartite graph, then every cycle of $G$ has even length.

### Exercise 12

An old puzzle shows a five-room house with sixteen doors, as in the picture. The problem is to imagine how one could walk around the whole house, passing through every door exactly once.

\(a) Is it possible to walk like this? Justify your answer.

\(b) Can one close one (or more) pair of doors so as to change the answer to (a)?

The sheet shows a 3D drawing of the house; below it is redrawn as a floor plan seen from above. Every gap in a wall is a door. The room letters $A$ to $E$ are added here for reference.

![[v2ex07_p26_five-room-house.svg|520]]

### Exercise 13

Is it possible for an insect moving along the edges of a cube to pass along every edge exactly once? Justify your answer.

### Exercise 14

Which of the following graphs are (a) Eulerian (*eulerowski*), (b) semi-Eulerian (*pół-eulerowski*)?

\(i) The complete graphs $K_n$

\(ii) The complete bipartite graphs $K_{n,m}$

\(iv) The cube $Q_k$

(Item (iii) is missing in the sheet.)

### Exercise 15

Which of the following graphs are (a) Hamiltonian (*hamiltonowski*), (b) semi-Hamiltonian (*pół-hamiltonowski*)?

\(i) The complete graphs $K_n$

\(ii) The complete bipartite graphs $K_{n,m}$

\(iv) The cube $Q_k$

### Exercise 16

\(a) Prove that if a bipartite graph $G$ has an odd number of vertices, then it is not Hamiltonian.

\(b) Deduce from this that the graph shown in the figure below is not Hamiltonian.

![[v2ex07_p27_hexagonal-graph.svg|340]]

### Exercise 17

Draw (if possible) a graph which is:

1. Eulerian and Hamiltonian
2. Eulerian and not Hamiltonian
3. Hamiltonian and not Eulerian
4. Eulerian and semi-Hamiltonian
5. Eulerian and not semi-Hamiltonian
6. Semi-Eulerian and Hamiltonian
7. Semi-Eulerian and semi-Hamiltonian
8. Semi-Eulerian and not Hamiltonian
9. Semi-Eulerian and not semi-Hamiltonian
10. Semi-Hamiltonian but not Hamiltonian
11. Eulerian and semi-Eulerian.

### Exercise 17.1

Draw (i) the smallest semi-Eulerian graph, (ii) the smallest Eulerian graph, (iii) the smallest Eulerian graph that is not Hamiltonian.

### Exercise 5 (pasted from a textbook, with the teacher's handwritten answers)

\(a) How many Hamilton cycles does the graph $K_{n,n}$ have, for $n \ge 2$? (Treat cycles as different if they have different starting points or different vertex sequences.)

> **Teacher's answer (handwritten):** $(n!)^2 \cdot 2$.

\(b) How many Hamilton paths are there in $K_{n,n-1}$, for $n \ge 2$?

> **Teacher's answer (handwritten):** $(n-1)!\,n!$.

(The pasted excerpt is cut off below (b); the beginning of a part (c) is not legible.)

### Exercise 18

If a graph $G$ has an Euler path (*ścieżka Eulera*, i.e. it is semi-Eulerian), is there a vertex $v$ in $G$ from which one can set off, pass along every edge exactly $6$ times, and return to $v$ (finish the walk at $v$)? Justify your answer.

### Exercise 19

In an arbitrary graph, must the number of vertices of odd degree be even? Justify your answer.

### Gray codes (*Kody Graya*)

A **Gray code** (*kod Graya*) of length $n$ is a sequence of all $2^n$ different strings of $n$ binary digits, arranged so that **two consecutive strings differ in exactly one digit and the last string differs in exactly one digit from the first string**. For example, **00, 01, 11, 10** is a Gray code of length $2$.

### Exercise 20

Give two examples of Gray codes of length $3$.

### Exercise 21

Show that Gray codes of length $n$ always exist.

### Exercise 22

The **complement of a graph** (*dopełnienie grafu*) $G$ is the graph with vertex set $V(G)$ that has an edge between distinct vertices $v$ and $w$ if $G$ has no edge joining $v$ and $w$. For example, the complement of every complete graph $K_n$ is the graph with no edges and $n$ vertices.

![[v2ex07_p28_complement-example.svg|300]]

\(a) Draw the complement of the graph shown in the figure above.

\(b) How many components (*składowe części*) does the complement from (a) have?

\(c) Show that if $G$ is not connected (*spójny*), then its complement is connected.

> **Teacher's proof (in green, written in English in the sheet):** Let $G$ be a disjoint graph on $n > 1$ vertices made up of $k$ parts. Without loss of generality group two (nonempty) super parts of $G$, call them $A$ and $B$, each containing $j$ and $k - j$ parts. The complement of $G$ will connect each vertex in $A$ with each vertex in $B$, thus forming a bipartite graph $K_{|V(A)|,\,|V(B)|}$ spanning all $n$ vertices. Hence it will be connected. $\blacksquare$
>
> (The sheet writes "bitartrate graph $N(|V(A)|, |V(B)|)$"; this is a typo for the complete bipartite graph $K_{|V(A)|,|V(B)|}$.)

\(d) Give an example of a graph that is isomorphic to its complement.

\(e) Is the converse (*zdanie odwrotne*) of the statement in (c) true? *If the complement of $G$ is connected, then $G$ is not connected.*

### Exercise 23

Let $G$ be a simple graph with $n$ vertices and $|E(G)|$ edges. How many edges does its complement have?

### Exercise 24

Show that the complement of a regular graph is also a regular graph.

### Theorem (*Twierdzenie*)

> Suppose that a graph $G$ has no loops and no multiple edges, and $|V(G)| = n \ge 3$. If
>
> $$\deg(v) + \deg(w) \ge n$$
>
> for every pair of vertices $v$ and $w$ that are not joined by an edge, then the graph $G$ is Hamiltonian.

(This is Ore's theorem.)

### Exercise 25

Let $G$ be the graph with vertex set $\{0, 1\}^3$ and edges between the vertices that differ in two or three positions. Does $G$ contain a Hamilton cycle (*cykl Hamiltona*)?

### Exercise 26

Show that every complement of the graph $Q_n$, for $n \ge 3$, is a Hamiltonian graph.

### Exercise 27

\(i) Find four Hamilton cycles in $K_9$, no two of which share an edge. *(There are 4.)*

\(ii) What is the length of the Hamilton cycles in $K_n$?

(iii)\* What is the maximum number of edge-disjoint (*rozłączne krawędziowo*) Hamilton cycles in $K_{2k+1}$?

> **Teacher's answer (partly in light grey, partly in red):** Answer: $k$. Show that: $\dfrac{\binom{2k+1}{2}}{2k+1} = k$.

### Exercise 28

A simple graph that is isomorphic to its complement is called *self-complementary*. Prove that if $G$ is self-complementary, then $G$ has $4k$ or $4k + 1$ vertices, where $k$ is an integer.

### Exercise 29\*

\(a) Show that there are exactly $2^{\binom{n}{2}}$ labelled simple graphs on $n$ vertices.

\(b) How many of these graphs have exactly $m$ edges?

### Exercise 30

If the graphs $G_1$, $G_2$ and $G_3$ are isomorphic, and $G_3$ is not isomorphic to a graph $H$, can $G_1$ or $G_2$ be isomorphic to $H$?

### Exercise 31

Prove that every cube (hypercube graph) $Q_n$, for $n \ge 2$, contains a Hamilton cycle. (Induction.)
