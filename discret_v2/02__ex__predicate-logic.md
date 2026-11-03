# Discrete Mathematics (dr Popieluch): Exercises 2, Predicate Logic

> Translated from `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`, pages 3 to 4.
> In the original some items are printed in colour (blue, purple, green, red); this seems to mark groups of items worked through in class.
> Faint grey text in the original (hints that were apparently meant to stay hidden) is reproduced here as "hint" notes.

## 2. Elements of logic (classical first-order predicate calculus, KRP)

- Syntax of the language of KRP,
- Semantics of KRP: interpretations, satisfiability, models, counterexamples.

## Syntax of KRP (grammar, translations)

### Exercise 1

Using the name constants $b$: Bolesław Chrobry (Boleslaus the Brave), $m$: Mieszko I, the function $f(x)$: the father of person $x$, and the predicates

- $Z(x)$: $x$ is green,
- $D(x)$: $x$ is made of wood,
- $M(x)$: $x$ is made of metal,
- $P(x, y)$: $x$ is the cause of $y$,
- $L(x, y)$: $x$ likes $y$,
- $LT(x, y, z)$: $x$ likes $y$ at the moment $z$,
- $P(x)$: $x$ is a doughnut,
- $x = y$: $x$ is equal to $y$ (or $x$ is $y$),

express the following sentences in the language of KRP:

- a) Everything is green.
- b) Some things are made of wood.
- c) Every green thing is made of wood.
- d) Some wooden things are not green.
- e) Everything has some cause.
- f) Some green things have no cause.
- g) If there is a cause of everything, then everything has some cause.
- h) If everything has some cause, then there is a cause of everything.
- i) Every person who is liked returns the feeling.
- j) Every person who is liked also likes someone.
- k) (\*) Every person who is liked also likes someone, but without reciprocation.
- l) Mieszko I is the father of Bolesław Chrobry.
- m) Everybody has liked somebody at some time.
- n) Nobody has ever liked anybody.
- o) There is at least one doughnut.
- p) There is only one doughnut.
- q) There are at least two doughnuts.
- r) There are exactly two doughnuts.
- s) There are at most two doughnuts.

## Semantics of KRP (satisfiability, models)

### Exercise 2

Give the truth values of the following expressions, where the domain is the set $\mathbb{N}$.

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

### Exercise 3

Determine the truth of the following sentences.

- (a) $\exists_{x < 0} (x^2 > 1000)$
- (b) $\forall_{x \in \mathbb{Z} \setminus \{0\}} \exists_{y \in \mathbb{Z} \setminus \{0\}} (xy = 1)$
- (c) $\exists_{b \in \mathbb{N}} \forall_{a \in \mathbb{N}} (a + b = a)$
- (d) $\forall_{x \in \mathbb{Q}} \big[x \neq 0 \longrightarrow \exists_{y \in \mathbb{Q}} (xy = 1)\big]$
- (e) $\exists_{x \in \mathbb{R}} \forall_{y \in \mathbb{R}} \exists_{z \in \mathbb{R}} (z = y^2 \wedge xyz = 1)$

### Exercise 4

The following expressions are laws of the calculus of quantifiers. Give examples showing that the implications cannot be replaced by equivalences. That is, give counterexamples to the converse implications.

- (a) $\models \big[(\forall x P(x)) \vee (\forall x Q(x))\big] \longrightarrow \big[\forall x (P(x) \vee Q(x))\big]$ (but not conversely)
- (b) $\models \big[\exists x (P(x) \wedge Q(x))\big] \longrightarrow \big[(\exists x P(x)) \wedge (\exists x Q(x))\big]$ (but not conversely)
- (c) $\models \big[\exists x \forall y\, \varphi(x, y)\big] \longrightarrow \big[\forall y \exists x\, \varphi(x, y)\big]$ (the law of swapping quantifiers)

The following three exercises are pasted into the sheet at this point (from another source, keeping its numbering):

**10.** Consider the sentence $\forall m \exists n [m + n = 7]$.

- (a) Is this sentence true if each domain is the set $\mathbb{N}$?
- (b) Is this sentence true if each domain is the set $\mathbb{Z}$?

**11.** Repeat exercise 10 for the sentence $\forall n \exists m [m + 1 = n]$.

**12.** Consider the sentence $\forall x \exists y [(x^2 + 1) y = 1]$.

- (a) Is this sentence true if each domain is the set $\mathbb{N}$?
- (b) Is this sentence true if each domain is the set $\mathbb{Q}$?
- (c) Is this sentence true if each domain is the set $\mathbb{R}$?

### Exercise 5

Using the language of arithmetic with equality $\{0, s, +, \times, <, =\}$ (here $s$ is the successor function, $s(x) = x + 1$), express the following properties and sentences:

- a) Every number is equal to itself.
- b) $P(x)$: $x$ is a prime number.
- c) $Q(x)$: $x$ is an even number.
- d) $D(x, y)$: $x$ divides $y$ (without remainder).
- e) $R(x)$: $x$ is an odd number.
- f) There are infinitely many prime numbers.
- g) Every even number greater than $2$ is the sum of two prime numbers (Goldbach's conjecture).

> Hints (faint grey in the original, next to b), c), d)):
>
> - b) $P(x) \equiv \forall y \forall z \big(\sim(x = s(0)) \wedge yz = x \longrightarrow (y = x \vee z = x)\big)$
> - c) $P(x) \equiv \exists y (x = y + y)$ (the letter $P$ is a slip for $Q$)
> - d) $D(x, y) \equiv \exists z (y = xz)$

### Exercise 6

Using the language of set theory with equality, i.e. $\{\in, =\}$, and a universe of discourse consisting of sets only, express the following properties and sentences:

- a) $P(x)$: $x$ is the empty set.
- b) There is only one empty set.
- c) $P(x, y)$: $x$ is a subset of $y$.
- d) $S(x, y)$: the union of the sets $x$ and $y$.
- e) $W(x, y)$: the intersection of the sets $x$ and $y$.
- f) Every set has its power set.
- g) Only sets exist.

### Example from class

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
