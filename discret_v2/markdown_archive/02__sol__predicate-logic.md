# Discrete Mathematics (dr Popieluch): Solutions 2, Predicate Logic

> Worked solutions written by Claude, not by the teacher. Check them against your class notes.
> They solve the exercises in `02__ex__predicate-logic.md` (source: `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`, pages 3 to 4).

**Conventions.** $\equiv$ between formulas means "if and only if". Where it matters, we say whether $0 \in \mathbb{N}$; the course uses $\mathbb{N} = \{0, 1, 2, \ldots\}$ in Exercise 5 (the language contains the constant $0$), but answers that change with the other convention are flagged.

## Exercise 1

The domain is "everything" (things, persons, moments of time). The sheet uses the letter $P$ twice: $P(x, y)$ (cause, two arguments) and $P(x)$ (doughnut, one argument); the number of arguments tells them apart. Items i) to n) talk about persons; since no predicate "is a person" is given, we read $L$ and $LT$ as only ever holding between persons.

- a) $\forall x\, Z(x)$
- b) $\exists x\, D(x)$
- c) $\forall x\, \big(Z(x) \longrightarrow D(x)\big)$
- d) $\exists x\, \big(D(x) \wedge \sim Z(x)\big)$
- e) $\forall x\, \exists y\, P(y, x)$ (for every $x$ there is a $y$ which causes $x$)
- f) $\exists x\, \big(Z(x) \wedge \sim\exists y\, P(y, x)\big)$
- g) $\exists y\, \forall x\, P(y, x) \longrightarrow \forall x\, \exists y\, P(y, x)$ (this is an instance of the law in Exercise 4(c), so it is always true)
- h) $\forall x\, \exists y\, P(y, x) \longrightarrow \exists y\, \forall x\, P(y, x)$ (the converse, not a law of logic)
- i) $\forall x\, \forall y\, \big(L(y, x) \longrightarrow L(x, y)\big)$ (whoever likes $x$ is liked back by $x$)
- j) $\forall x\, \big(\exists y\, L(y, x) \longrightarrow \exists z\, L(x, z)\big)$
- k) $\forall x\, \Big(\exists y\, L(y, x) \longrightarrow \exists z\, \big(L(x, z) \wedge \sim L(z, x)\big)\Big)$
- l) $f(b) = m$
- m) $\forall x\, \exists y\, \exists t\, LT(x, y, t)$
- n) $\sim\exists x\, \exists y\, \exists t\, LT(x, y, t)$, equivalently $\forall x\, \forall y\, \forall t\, \sim LT(x, y, t)$
- o) $\exists x\, P(x)$
- p) $\exists x\, \big(P(x) \wedge \forall y\, (P(y) \longrightarrow y = x)\big)$
- q) $\exists x\, \exists y\, \big(P(x) \wedge P(y) \wedge \sim(x = y)\big)$
- r) $\exists x\, \exists y\, \Big(P(x) \wedge P(y) \wedge \sim(x = y) \wedge \forall z\, \big(P(z) \longrightarrow (z = x \vee z = y)\big)\Big)$
- s) $\forall x\, \forall y\, \forall z\, \Big(\big(P(x) \wedge P(y) \wedge P(z)\big) \longrightarrow (x = y \vee x = z \vee y = z)\Big)$

Note on p): "only one" is read as "exactly one". Note on s): "at most two" also allows zero or one doughnut, which is why it is written with $\forall$ and no existence claim.

## Exercise 2

### Domain $\mathbb{N}$

- (a) $\forall m \exists n (2n = m)$: **false**. For $m = 1$ there is no natural $n$ with $2n = 1$ (not every number is even).
- (b) $\exists n \forall m (2m = n)$: **false**. One $n$ would have to equal $2 \cdot 1$ and $2 \cdot 2$ at the same time.
- (c) $\forall m \exists n (2m = n)$: **true**. Take $n = 2m$.
- (d) $\exists n \forall m (2n = m)$: **false**. All $m$ would have to be equal to the single number $2n$.
- (e') $\sim\exists m \exists n (2n = m)$: **false**, because $\exists m \exists n (2n = m)$ is true (e.g. $n = 1, m = 2$).
- (e) $\forall m \forall n \sim(2n = m)$: **false**, the same counterexample $n = 1, m = 2$. (In fact (e) and (e') are equivalent formulas.)
- (f) $\forall n \exists m (n < m)$: **true**. Take $m = n + 1$.
- (g) $\exists m \forall n (n < m)$: **false**. For $n = m$ we get $m < m$, which fails; there is no largest natural number.

These answers do not depend on whether $0 \in \mathbb{N}$.

### Domain $\mathbb{R}$

- (a) $\forall x \exists y (xy = 1)$: **false**. For $x = 0$ we get $0 \cdot y = 0 \neq 1$.
- (b) $\exists y \forall x (xy = 1)$: **false**. Again $x = 0$ fails for every $y$.
- (c) $\exists x \exists y (xy = 1)$: **true**, e.g. $x = y = 1$.
- (d) $\forall x \forall y [(x + y)^2 = x^2 + y^2]$: **false**. Since $(x + y)^2 = x^2 + 2xy + y^2$, the equation says $2xy = 0$; for $x = y = 1$ we get $4 \neq 2$.
- (e) $\forall x \exists y [(x + y)^2 = x^2 + y^2]$: **true**. Take $y = 0$; then $2xy = 0$.
- (f) $\exists y \forall x [(x + y)^2 = x^2 + y^2]$: **true**. The same $y = 0$ works for every $x$.
- (g) $\exists x \exists y [(x + 2y = 4) \wedge (2x - y = 2)]$: **true**. From the first equation $x = 4 - 2y$; substituting, $8 - 4y - y = 2$, so $y = \tfrac{6}{5}$ and $x = \tfrac{8}{5}$. Check: $\tfrac{8}{5} + \tfrac{12}{5} = 4$ and $\tfrac{16}{5} - \tfrac{6}{5} = 2$.
- (h) $\exists x \exists y [x^2 + y^2 + 1 = 2xy]$: **false**. The equation is equivalent to $(x - y)^2 + 1 = 0$, impossible for real numbers since $(x - y)^2 \geq 0$. This agrees with the teacher's hint "not in $\mathbb{R}$".

## Exercise 3

- (a) $\exists_{x < 0} (x^2 > 1000)$: **true**, e.g. $x = -100$ gives $x^2 = 10000 > 1000$.
- (b) $\forall_{x \in \mathbb{Z} \setminus \{0\}} \exists_{y \in \mathbb{Z} \setminus \{0\}} (xy = 1)$: **false**. For $x = 2$ we would need $y = \tfrac{1}{2} \notin \mathbb{Z}$. Only $x = \pm 1$ have integer inverses.
- (c) $\exists_{b \in \mathbb{N}} \forall_{a \in \mathbb{N}} (a + b = a)$: **true if $0 \in \mathbb{N}$**, with $b = 0$ (the neutral element of addition). If $\mathbb{N} = \{1, 2, \ldots\}$, it is false, since $a + b > a$ for every $b \geq 1$.
- (d) $\forall_{x \in \mathbb{Q}} \big[x \neq 0 \longrightarrow \exists_{y \in \mathbb{Q}} (xy = 1)\big]$: **true**. If $x = \tfrac{a}{b} \neq 0$, then $y = \tfrac{b}{a} \in \mathbb{Q}$.
- (e) $\exists_{x \in \mathbb{R}} \forall_{y \in \mathbb{R}} \exists_{z \in \mathbb{R}} (z = y^2 \wedge xyz = 1)$: **false**. Whatever $x$ is chosen, take $y = 0$: then $z = 0$ and $xyz = 0 \neq 1$.

## Exercise 4

In each case we give an interpretation (domain and meaning of the predicates) in which the converse implication is false.

**(a)** Converse: $\forall x (P(x) \vee Q(x)) \longrightarrow (\forall x P(x)) \vee (\forall x Q(x))$.
Domain $\mathbb{N}$, $P(x)$: "$x$ is even", $Q(x)$: "$x$ is odd". Every number is even or odd, so the antecedent is true. But not every number is even and not every number is odd, so the consequent is false. **The converse fails.**

**(b)** Converse: $(\exists x P(x)) \wedge (\exists x Q(x)) \longrightarrow \exists x (P(x) \wedge Q(x))$.
The same interpretation: there is an even number and there is an odd number (antecedent true), but no number is both even and odd (consequent false). **The converse fails.**

**(c)** Converse: $\forall y \exists x\, \varphi(x, y) \longrightarrow \exists x \forall y\, \varphi(x, y)$.
Domain $\mathbb{N}$, $\varphi(x, y)$: "$x > y$". For every $y$ there is a larger $x$ (namely $y + 1$), so the antecedent is true. But there is no $x$ larger than every $y$ (take $y = x$), so the consequent is false. **The converse fails.** (Another everyday example: domain = people, $\varphi(x, y)$: "$x$ is the mother of $y$". Everyone has a mother, but nobody is the mother of everyone.)

### Exercise 10

$\forall m \exists n [m + n = 7]$: we need $n = 7 - m$.

- (a) Domain $\mathbb{N}$: **false**. For $m = 8$ we would need $n = -1 \notin \mathbb{N}$.
- (b) Domain $\mathbb{Z}$: **true**. $n = 7 - m$ is always an integer.

### Exercise 11

$\forall n \exists m [m + 1 = n]$: we need $m = n - 1$.

- (a) Domain $\mathbb{N}$: **false**. If $0 \in \mathbb{N}$, then $n = 0$ would need $m = -1$; if $\mathbb{N} = \{1, 2, \ldots\}$, then $n = 1$ would need $m = 0 \notin \mathbb{N}$. Either way the smallest natural number has no predecessor.
- (b) Domain $\mathbb{Z}$: **true**. $m = n - 1 \in \mathbb{Z}$.

### Exercise 12

$\forall x \exists y [(x^2 + 1) y = 1]$: we need $y = \dfrac{1}{x^2 + 1}$, which is always defined since $x^2 + 1 \geq 1$.

- (a) Domain $\mathbb{N}$: **false**. For $x = 1$ we need $2y = 1$, i.e. $y = \tfrac{1}{2} \notin \mathbb{N}$. (Only $x = 0$ works.)
- (b) Domain $\mathbb{Q}$: **true**. If $x$ is rational, so is $x^2 + 1 \neq 0$ and so is its inverse.
- (c) Domain $\mathbb{R}$: **true**, for the same reason.

## Exercise 5

Domain: $\mathbb{N} = \{0, 1, 2, \ldots\}$; $s(0) = 1$, $s(s(0)) = 2$. We write $yz$ for $y \times z$.

- a) $\forall x\, (x = x)$
- b) $P(x) \equiv s(0) < x \wedge \forall y\, \forall z\, \big(y \times z = x \longrightarrow (y = s(0) \vee z = s(0))\big)$

  (A prime is a number greater than $1$ whose only factorizations are $1 \cdot x$ and $x \cdot 1$.)

  **Remark on the grey hint.** The hint $\forall y \forall z \big(\sim(x = s(0)) \wedge yz = x \longrightarrow (y = x \vee z = x)\big)$ excludes $x = 1$ but not $x = 0$: for $x = 0$, every product $yz = 0$ has $y = 0$ or $z = 0$, i.e. $y = x$ or $z = x$, so the hint would declare $0$ a prime. Replacing $\sim(x = s(0))$ by $s(0) < x$ (as in the "Example from class") fixes this.

- c) $Q(x) \equiv \exists y\, (x = y + y)$
- d) $D(x, y) \equiv \exists z\, (y = x \times z)$
- e) $R(x) \equiv \exists y\, \big(x = s(y + y)\big)$, or simply $R(x) \equiv \sim Q(x)$ (in $\mathbb{N}$ every number is even or odd, but not both)
- f) $\forall x\, \exists y\, \big(x < y \wedge P(y)\big)$, with $P$ the formula from b) (above every number there is a prime, so there is no largest prime)
- g) $\forall x\, \Big(\big(Q(x) \wedge s(s(0)) < x\big) \longrightarrow \exists y\, \exists z\, \big(P(y) \wedge P(z) \wedge x = y + z\big)\Big)$

To get a formula purely in the language $\{0, s, +, \times, <, =\}$, substitute the defining formulas for $P$ and $Q$ (renaming bound variables so they do not clash).

## Exercise 6

All variables range over sets. We write $\alpha \equiv \beta$ for "$\alpha$ if and only if $\beta$".

- a) $P(x) \equiv \forall y\, \sim(y \in x)$ (nothing is an element of $x$)
- b) $\exists x\, \Big(\forall y\, \sim(y \in x) \wedge \forall z\, \big(\forall y\, \sim(y \in z) \longrightarrow z = x\big)\Big)$

  (In set theory this follows from the axiom of extensionality, but it can be stated as above.)

- c) $P(x, y) \equiv \forall z\, (z \in x \longrightarrow z \in y)$
- d) The language has no function symbols, so "the union of $x$ and $y$" is expressed as a relation with a third argument $u$ ("$u$ is the union of $x$ and $y$"):

  $$S(x, y, u) \equiv \forall z\, \big(z \in u \equiv (z \in x \vee z \in y)\big)$$

  The fact that the union always exists: $\forall x\, \forall y\, \exists u\, S(x, y, u)$.

- e) In the same way, "$w$ is the intersection of $x$ and $y$":

  $$W(x, y, w) \equiv \forall z\, \big(z \in w \equiv (z \in x \wedge z \in y)\big)$$

- f) "$p$ is the power set of $x$" means: the elements of $p$ are exactly the subsets of $x$. Using c):

  $$\forall x\, \exists p\, \forall z\, \big(z \in p \equiv \forall u\, (u \in z \longrightarrow u \in x)\big)$$

- g) Since the universe of discourse consists of sets only, "only sets exist" is automatically true in it and can be written as any always true sentence, e.g. $\forall x\, (x = x)$. To make the statement say something, the language would need an extra predicate $Set(x)$ ("$x$ is a set", for a universe that could also contain non-sets, so-called urelements); then the sentence is $\forall x\, Set(x)$.

## Example from class

All three formulas in the example are correct definitions of "$x$ is prime" (for $x \in \mathbb{N}$):

- In the first, $x > 1$ and every factorization $x = yz$ has a factor equal to $1$.
- In the second, every factorization has a factor equal to $x$; for $x > 1$ this is the same, because $yz = x$ with $y = x$ forces $z = 1$ (and vice versa).
- The third says literally: $x > 1$ and $x$ is not a product of two numbers both greater than $1$.

Note that in the first two formulas the conjunct $x > s(0)$ sits inside $\forall y \forall z$; since it does not depend on $y$ and $z$, it can be moved outside, giving the form used in Exercise 5 b).
