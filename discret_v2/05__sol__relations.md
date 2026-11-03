# Discrete Mathematics (dr Popieluch): Solutions 5, Relations

> Worked solutions written by Claude, not by the teacher. Check them against your class notes.
>
> Solutions to [[05__ex__relations]] (chapter 5 of `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`). The numbering follows the exercise sheet.

## Definitions used

For a relation $R$ on a set $A$:

| Property | Definition |
|---|---|
| reflexive | $(x, x) \in R$ for every $x \in A$ |
| irreflexive | $(x, x) \notin R$ for every $x \in A$ |
| symmetric | $(x, y) \in R \Rightarrow (y, x) \in R$ |
| antisymmetric | $(x, y) \in R \wedge (y, x) \in R \Rightarrow x = y$ |
| transitive | $(x, y) \in R \wedge (y, z) \in R \Rightarrow (x, z) \in R$ |
| equivalence relation | reflexive, symmetric and transitive |

The **transitive closure** $R^{+}$ is the smallest transitive relation containing $R$: $(x, y) \in R^{+}$ exactly when there is a chain $x = x_0\, R\, x_1\, R\, \dots\, R\, x_k = y$ with $k \geq 1$.

A useful shortcut: if $R$ is defined by $(x, y) \in R \iff f(x) = f(y)$ for some function $f$, then $R$ is automatically an equivalence relation (equality is reflexive, symmetric and transitive), and its classes are the nonempty sets $f^{-1}(c)$. We use this several times below.

## Exercise 1

$A = \{0, 1, 2, 3\}$.

### a) $m + n = 3$

$$
R = \{(0,3), (3,0), (1,2), (2,1)\}
$$

- reflexive: **no**, e.g. $(0,0) \notin R$.
- irreflexive: **yes**, $m + m = 3$ has no integer solution (3 is odd).
- symmetric: **yes**, $m + n = n + m$.
- antisymmetric: **no**, $(0,3), (3,0) \in R$ with $0 \neq 3$.
- transitive: **no**, $(0,3), (3,0) \in R$ but $(0,0) \notin R$.

### b) $m - n$ even

$m - n$ is even exactly when $m$ and $n$ have the same parity:

$$
R = \{(0,0), (0,2), (2,0), (2,2), (1,1), (1,3), (3,1), (3,3)\} = \{0,2\}^2 \cup \{1,3\}^2
$$

- reflexive: **yes**, $m - m = 0$ is even.
- irreflexive: **no**.
- symmetric: **yes**, $n - m = -(m - n)$.
- antisymmetric: **no**, $(0,2), (2,0) \in R$.
- transitive: **yes**, $m - k = (m - n) + (n - k)$ is a sum of two even numbers.

So $R$ is an **equivalence relation** with classes $\{0, 2\}$ and $\{1, 3\}$.

### c) $m + n \in A$, i.e. $m + n \leq 3$

$$
R = \{(0,0), (0,1), (0,2), (0,3), (1,0), (1,1), (1,2), (2,0), (2,1), (3,0)\}
$$

- reflexive: **no**, $(2,2) \notin R$ because $4 \notin A$.
- irreflexive: **no**, $(0,0) \in R$.
- symmetric: **yes**.
- antisymmetric: **no**, $(0,1), (1,0) \in R$.
- transitive: **no**, $(2,0), (0,2) \in R$ but $(2,2) \notin R$.

### d) $mn = m$

$mn = m \iff m(n - 1) = 0 \iff m = 0$ or $n = 1$:

$$
R = \{(0,0), (0,1), (0,2), (0,3), (1,1), (2,1), (3,1)\}
$$

- reflexive: **no**, $(2,2) \notin R$.
- irreflexive: **no**, $(0,0) \in R$.
- symmetric: **no**, $(0,2) \in R$ but $(2,0) \notin R$.
- antisymmetric: **yes**. A pair $(m, n)$ with $m \neq n$ is in $R$ only if $m = 0$ or $n = 1$. If both $(m,n)$ and $(n,m)$ were in $R$ with $m \ne n$, we would need ($m = 0$ or $n = 1$) and ($n = 0$ or $m = 1$), which forces $\{m, n\} = \{0, 1\}$; but $(1, 0) \notin R$.
- transitive: **yes**. Let $(a, b), (b, c) \in R$. If $a = 0$, then $(0, c) \in R$ for every $c$. If $a \neq 0$, then $b = 1$, and $(1, c) \in R$ forces $c = 1$, so $(a, c) = (a, 1) \in R$.

### e) $m = \max\{n, 1\}$

For $n = 0, 1, 2, 3$ we get $m = 1, 1, 2, 3$:

$$
R = \{(1,0), (1,1), (2,2), (3,3)\}
$$

- reflexive: **no**, $(0,0) \notin R$.
- irreflexive: **no**, $(1,1) \in R$.
- symmetric: **no**, $(1,0) \in R$ but $(0,1) \notin R$.
- antisymmetric: **yes**, the only pair with different coordinates is $(1,0)$.
- transitive: **yes**. The only chains are $(1,1),(1,0)$ giving $(1,0) \in R$, and chains through diagonal pairs, which give back the same pair.

### Summary

| | refl. | irrefl. | symm. | antisymm. | trans. |
|---|---|---|---|---|---|
| a) $m+n=3$ | no | yes | yes | no | no |
| b) $m-n$ even | yes | no | yes | no | yes |
| c) $m+n \in A$ | no | no | yes | no | no |
| d) $mn = m$ | no | no | no | yes | yes |
| e) $m = \max\{n,1\}$ | no | no | no | yes | yes |

## Exercise 2.1

*Interpretation:* the sheet says "Exercise 2", but there is no Exercise 2 in this chapter; we compute the transitive closures of the relations from Exercise 1.

- a) Chains $0 \to 3 \to 0$ and $1 \to 2 \to 1$ add the diagonal pairs:
  $$R^{+} = \{0,3\}^2 \cup \{1,2\}^2 = \{(0,0),(0,3),(3,0),(3,3),(1,1),(1,2),(2,1),(2,2)\}.$$
- b) $R$ is already transitive, so $R^{+} = R$.
- c) Every element is related to $0$ and $0$ is related to every element, so $x\, R\, 0\, R\, y$ for all $x, y$. Hence $R^{+} = A \times A$ (all 16 pairs).
- d) $R$ is already transitive, so $R^{+} = R$.
- e) $R$ is already transitive, so $R^{+} = R$.

## Exercise 3

$A \neq \emptyset$.

**a) The empty relation $R = \emptyset$.**

- reflexive: **no** (there is some $x \in A$ and $(x, x) \notin R$).
- irreflexive: **yes**.
- symmetric, antisymmetric, transitive: **yes**, all three hold vacuously because their hypotheses are never satisfied.
- Not an equivalence relation (not reflexive).

**b) The full relation $R = A \times A$.**

- reflexive: **yes**; irreflexive: **no**.
- symmetric: **yes**; transitive: **yes**.
- antisymmetric: **only when $|A| = 1$**. If $A$ has two distinct elements $x, y$, then $(x,y), (y,x) \in R$.
- It is an equivalence relation with a single class, $A$ itself.

## Exercise 4

**(i) No.** The relation $\{(a, a)\}$ on $\{a\}$ is antisymmetric but not irreflexive. (The converse fails too: $\{(1,2),(2,1)\}$ is irreflexive but not antisymmetric.)

**(ii) Yes.** For example the empty relation, or the identity relation $\{(x,x) : x \in A\}$. In fact a relation is both symmetric and antisymmetric exactly when it contains only diagonal pairs: if $(x, y) \in R$ then symmetry gives $(y, x) \in R$, and antisymmetry gives $x = y$.

**(iii) No.** On $A = \{1, 2, 3\}$ take

$$
R = \{(1,1),(2,2),(3,3),(1,2),(2,1),(2,3),(3,2)\}.
$$

It is reflexive and symmetric, but $(1,2), (2,3) \in R$ while $(1,3) \notin R$.

**(iv) No.** On $\{1, 2\}$ take $R = \{(1,2),(2,1)\}$. It is symmetric, but $(1,2),(2,1) \in R$ and $(1,1) \notin R$.

## Exercise 13*

Represent $R$ by its $n \times n$ adjacency matrix $M$ ($M_{xy} = 1$ iff $(x, y) \in R$). A relation is the same thing as a binary matrix, so there are $2^{n^2}$ relations in total.

**(i) Reflexive:** the $n$ diagonal entries are forced to be $1$; the other $n^2 - n$ entries are free:
$$\boxed{2^{n^2 - n}}.$$
**Irreflexive:** the diagonal is forced to be $0$; the count is the same, $2^{n^2 - n}$.

**(ii) Symmetric:** the matrix is determined by the diagonal ($n$ free entries) and the part above the diagonal ($\binom{n}{2} = \frac{n^2 - n}{2}$ free entries); the part below is a mirror image:
$$\boxed{2^{n} \cdot 2^{\frac{n^2 - n}{2}} = 2^{\frac{n^2 + n}{2}}}.$$

**(iii) Antisymmetric:** the diagonal is free ($2^n$ choices). For each of the $\binom{n}{2}$ unordered pairs $\{x, y\}$, $x \neq y$, there are exactly 3 allowed options: neither pair, only $(x, y)$, only $(y, x)$:
$$\boxed{2^{n} \cdot 3^{\binom{n}{2}}}.$$

These agree with the teacher's answers (printed under the heading "Exercise 9\*"). Check for $n = 3$ (verified by enumerating all $2^9$ relations): reflexive $2^6 = 64$, irreflexive $64$, symmetric $2^6 = 64$, antisymmetric $2^3 \cdot 3^3 = 216$.

## 5.1. Equivalence relations

### Exercise 4.1

$(a, b) \in R$ iff $a, b \in \{0,1\}^3$ differ in exactly one position. These pairs are exactly the edges of the cube graph $Q_3$ (each edge in both directions):

![[v2sol05_p18_cube-q3.svg|360]]

- (i) reflexive: **no**, a word differs from itself in $0$ positions.
- (ii) irreflexive: **yes**, for the same reason.
- (iii) symmetric: **yes**, "differ in exactly one position" does not depend on the order.
- (iv) antisymmetric: **no**, $(001, 011)$ and $(011, 001)$ are both in $R$.
- (v) transitive: **no**, $(000, 001), (001, 000) \in R$ but $(000, 000) \notin R$. (Also $(000,001),(001,011) \in R$, but $000$ and $011$ differ in two positions.)
- (vi) **not an equivalence relation**, so there are no equivalence classes to describe.

### Exercise 4.2

$(a, b) \in R$ iff $a$ and $b$ contain the same number of ones. This is of the form $f(a) = f(b)$ with $f(a) =$ number of ones in $a$.

- (i) reflexive: **yes**; (ii) irreflexive: **no**.
- (iii) symmetric: **yes**; (v) transitive: **yes** (equality of numbers is symmetric and transitive).
- (iv) antisymmetric: **no**, $(101, 011)$ and $(011, 101)$ are both in $R$.
- (vi) **equivalence relation**, with 4 classes (by the number of ones):

$$
\{000\},\quad \{001, 010, 100\},\quad \{011, 101, 110\},\quad \{111\}.
$$

### Exercise 4.3

Let $w(a)$ be the number of ones in $a \in \{0,1\}^4$; $(a, b) \in R$ iff $3 \mid w(a) - w(b)$, i.e. iff $w(a) \equiv w(b) \pmod 3$. This is of the form $f(a) = f(b)$ with $f(a) = w(a) \bmod 3$.

- (i) reflexive: **yes**, $w(a) - w(a) = 0$ is divisible by 3.
- (ii) irreflexive: **no**.
- (iii) symmetric: **yes**, if $3 \mid d$ then $3 \mid -d$.
- (iv) antisymmetric: **no**, e.g. $(0010, 1111)$ and $(1111, 0010)$ are both in $R$.
- (v) transitive: **yes**, $w(a) - w(c) = (w(a) - w(b)) + (w(b) - w(c))$ is a sum of two multiples of 3.
- (vi) **equivalence relation**. The weights are $0, 1, 2, 3, 4$; modulo 3 they fall into three classes:

| class | weights | elements | size |
|---|---|---|---|
| $w \equiv 0$ | 0, 3 | $0000,\ 0111,\ 1011,\ 1101,\ 1110$ | 5 |
| $w \equiv 1$ | 1, 4 | $0001,\ 0010,\ 0100,\ 1000,\ 1111$ | 5 |
| $w \equiv 2$ | 2 | $0011,\ 0101,\ 0110,\ 1001,\ 1010,\ 1100$ | 6 |

### Exercise 4.4

Same as 4.3, with 2 instead of 3: $(a, b) \in R$ iff $w(a) \equiv w(b) \pmod 2$.

- (i) reflexive **yes**, (ii) irreflexive **no**, (iii) symmetric **yes**, (iv) antisymmetric **no** (e.g. $(1010, 1111)$ and $(1111, 1010)$), (v) transitive **yes**; the arguments are the same as in 4.3.
- (vi) **equivalence relation** with 2 classes of 8 elements each:
  - even number of ones: $0000$, the six words of weight 2, and $1111$;
  - odd number of ones: the four words of weight 1 and the four words of weight 3.

## Exercise 5

$(n, m) \in R$ iff $nm \geq 0$, on $\mathbb{Z}$.

- (i) reflexive: **yes**, $n^2 \geq 0$.
- (ii) irreflexive: **no**.
- (iii) symmetric: **yes**, $nm = mn$.
- (iv) antisymmetric: **no**, $(1, 2)$ and $(2, 1)$ are both in $R$.
- (v) transitive: **no**, $(1, 0) \in R$ and $(0, -1) \in R$ (products equal $0$), but $1 \cdot (-1) = -1 < 0$, so $(1, -1) \notin R$. The number $0$ "connects" the positive and negative numbers.
- (vi) **not an equivalence relation.**

## Exercise 6

$R(a, b)$: $a$ and $b$ have **at least one** common parent.

- reflexive: **yes**, every person shares their parents with themselves.
- symmetric: **yes**.
- transitive: **no**. Half-siblings give a counterexample: let $a$ and $b$ have the same mother (but different fathers), and let $b$ and $c$ have the same father (but different mothers). Then $R(a, b)$ and $R(b, c)$, yet $a$ and $c$ may have no common parent at all.

So $R$ is **not an equivalence relation**.

## Exercise 6.1

$R(a, b)$: $a$ and $b$ have **the same (both) parents**. Assuming each person has exactly one pair of (biological) parents, this is of the form $f(a) = f(b)$, where $f(a)$ is the pair of parents of $a$.

- reflexive, symmetric, transitive: **yes**, so $R$ is an **equivalence relation**.
- The equivalence class of a person $a$ consists of $a$ together with all of $a$'s full siblings: the class of a pair of parents is the set of all their common children. (A person without full siblings forms a one-element class.)

## Exercise 7

- Reflexive: **yes**, all five pairs $(a,a), \dots, (e,e)$ are in $E$.
- Symmetric: **yes**, every non-diagonal pair appears together with its reverse: $(a,b)/(b,a)$, $(c,d)/(d,c)$, $(d,e)/(e,d)$, $(c,e)/(e,c)$.
- Transitive: **yes**. The non-diagonal pairs connect only $a$ with $b$, and $c, d, e$ with each other; inside $\{c, d, e\}$ every pair is present, and inside $\{a, b\}$ every pair is present, so no chain leads to a missing pair.

So $E$ is an **equivalence relation** with classes

$$
[a] = \{a, b\}, \qquad [c] = \{c, d, e\}.
$$

## Exercise 8

$(A, B) \in R$ iff $|A| = |B|$, on $\wp(X)$ with $|X| = n$. This is of the form $f(A) = f(B)$ with $f(A) = |A|$, so $R$ is an **equivalence relation**.

The classes are, for $k = 0, 1, \dots, n$,

$$
\mathcal{C}_k = \{A \subseteq X : |A| = k\},
$$

the family of all $k$-element subsets of $X$; $|\mathcal{C}_k| = \binom{n}{k}$. There are $n + 1$ classes (and indeed $\sum_{k} \binom{n}{k} = 2^n = |\wp(X)|$).

## Exercise 8.1

$(A, B) \in R$ iff $\min A = \min B$. (The phrase "for all $A, B \in X$" in the statement just means that this rule defines $R$ for every pair.) This is of the form $f(A) = f(B)$ with $f(A) = \min A$, which is well defined because every set in $X$ is nonempty. So $R$ is an **equivalence relation** with classes

$$
\min = 1:\ \big\{\{1\}, \{1,2\}, \{1,3\}, \{1,2,3\}\big\}, \qquad
\min = 2:\ \big\{\{2\}, \{2,3\}\big\}, \qquad
\min = 3:\ \big\{\{3\}\big\}.
$$

## Exercise 12.3

$(m, n) \in R$ iff $5 \mid m^2 - n^2$, i.e. iff $m^2 \equiv n^2 \pmod 5$. This is of the form $f(m) = f(n)$ with $f(m) = m^2 \bmod 5$, so $R$ is an **equivalence relation**. (Directly: $5 \mid 0$; if $5 \mid m^2 - n^2$ then $5 \mid n^2 - m^2$; and $m^2 - k^2 = (m^2 - n^2) + (n^2 - k^2)$.)

Squares modulo 5:

| $m \bmod 5$ | 0 | 1 | 2 | 3 | 4 |
|---|---|---|---|---|---|
| $m^2 \bmod 5$ | 0 | 1 | 4 | 4 | 1 |

So there are **3 classes**:

$$
\{m : m \equiv 0 \!\!\pmod 5\} = \{\dots, -5, 0, 5, 10, \dots\},
$$
$$
\{m : m \equiv \pm 1 \!\!\pmod 5\} = \{\dots, -4, -1, 1, 4, 6, 9, \dots\},
$$
$$
\{m : m \equiv \pm 2 \!\!\pmod 5\} = \{\dots, -3, -2, 2, 3, 7, 8, \dots\}.
$$

## Exercise 10

Equivalence relations on a set correspond one to one to (unordered) partitions of that set: the classes of an equivalence relation form a partition, and conversely a partition $\{B_1, \dots, B_k\}$ defines the equivalence relation "$x$ and $y$ lie in the same block". So we count partitions of $\{0, 1, 2, 3\}$ by block sizes:

| block sizes | number of partitions |
|---|---|
| $4$ | $1$ |
| $3 + 1$ | $\binom{4}{3} = 4$ |
| $2 + 2$ | $\frac{1}{2}\binom{4}{2} = 3$ |
| $2 + 1 + 1$ | $\binom{4}{2} = 6$ |
| $1 + 1 + 1 + 1$ | $1$ |
| **total** | $\mathbf{15}$ |

**Answer: 15** equivalence relations (the Bell number $B_4$). The teacher's grey answer lists $1111 = 1$, $112 = 6$, $22 = 3$, $31 = 4$ (which adds up to 14) and gives the total 15; the single-block partition $\{\{0,1,2,3\}\}$ (the full relation) is the missing term $4 = 1$.

## Exercise 11

$\big((k, l), (m, n)\big) \in R$ iff $k + n = l + m$, which is equivalent to $k - l = m - n$. So $R$ is of the form $f(k, l) = f(m, n)$ with $f(k, l) = k - l \in \mathbb{Z}$, hence an **equivalence relation**. (Directly: $k + l = l + k$; the condition is symmetric; and from $k + n = l + m$ and $m + q = n + p$ we get $k + q = l + p$ by adding and cancelling $m + n$.)

The classes are indexed by the integers $d$:

$$
[d] = \{(k, l) \in \mathbb{N}^2 : k - l = d\}, \qquad d \in \mathbb{Z},
$$

for example $[0] = \{(0,0), (1,1), (2,2), \dots\}$, $[2] = \{(2,0), (3,1), (4,2), \dots\}$, $[-1] = \{(0,1), (1,2), (2,3), \dots\}$. Each class lies on a diagonal line of the grid $\mathbb{N}^2$. (This is exactly how the integers are constructed from the natural numbers: the pair $(k, l)$ "represents" the integer $k - l$.) If $\mathbb{N}$ is taken to start at 1 instead of 0, the description is the same.

## Exercise 12

$(m, n) \in R$ iff $3 \mid m - n$, i.e. $m$ and $n$ give the same remainder when divided by 3. Equivalence relation: $3 \mid 0$; $3 \mid d \Rightarrow 3 \mid -d$; $m - k = (m - n) + (n - k)$. Classes on $A = \{-4, \dots, 4\}$:

$$
\text{remainder } 0:\ \{-3, 0, 3\}, \qquad
\text{remainder } 1:\ \{-2, 1, 4\}, \qquad
\text{remainder } 2:\ \{-4, -1, 2\}.
$$

(Remainders are taken in $\{0, 1, 2\}$; e.g. $-4 = 3 \cdot (-2) + 2$.)

## Exercise 12.1

*(The sheet prints "$4, 56, 7$" at the end of the set; this is a typo for $4, 5, 6, 7$.)*

Same argument as in Exercise 12, with 5 instead of 3. Classes on $A = \{-7, \dots, 7\}$ (15 elements):

| remainder mod 5 | class |
|---|---|
| 0 | $\{-5, 0, 5\}$ |
| 1 | $\{-4, 1, 6\}$ |
| 2 | $\{-3, 2, 7\}$ |
| 3 | $\{-7, -2, 3\}$ |
| 4 | $\{-6, -1, 4\}$ |

## Exercise 12.2

Same relation on all of $\mathbb{Z}$: an **equivalence relation** (same proof) with the 5 residue classes modulo 5:

$$
[r] = \{5k + r : k \in \mathbb{Z}\}, \qquad r = 0, 1, 2, 3, 4,
$$

e.g. $[0] = \{\dots, -10, -5, 0, 5, 10, \dots\}$, $[1] = \{\dots, -9, -4, 1, 6, 11, \dots\}$, and so on.

## Exercise 13* (second occurrence)

Same exercise as the first Exercise 13* above; see the solution there.

## Exercises 14.1 and 14.2

**Definitions.** $R$ is **Euclidean** if $\forall x, y, z\ \big((x R y \wedge x R z) \Rightarrow y R z\big)$. A relation $R$ on a set $S$ is **serial** if every $s \in S$ has some $t \in S$ with $s R t$, and **universal** if $s R t$ for all $s, t \in S$ (i.e. $R \cap (S \times S) = S \times S$). $R[x] = \{y : x R y\}$, and $R^{+}[x]$ is the set of all $y$ reachable from $x$ by a chain of $R$-steps of length $\geq 1$.

We prove 14.2 first; 14.1 then follows.

**Three facts** about a Euclidean $R$:

1. **$R[u]$ is universal for every $u$.** If $y, z \in R[u]$, then $u R y$ and $u R z$, so $y R z$. (With $z = y$ this also gives $y R y$.)
2. **If $u R v$, then $R[u] \subseteq R[v]$.** If $u R w$, then $u R v$ and $u R w$ give $v R w$.
3. **If $t R u$ and $u R v$, then $R[v] = R[u]$.** By fact 1 (applied to $t$), $u R u$. From $u R v$ and $u R u$ we get $v R u$. Now fact 2 gives $R[u] \subseteq R[v]$ (from $u R v$) and $R[v] \subseteq R[u]$ (from $v R u$).

**Proof of 14.2.** Fix $x$. If $R[x] = \emptyset$, then $R^{+}[x] = \emptyset$ and the claim holds trivially. Otherwise choose $y_1 \in R[x]$ and put $S = R[y_1]$.

- *$S$ does not depend on the choice of $y_1$:* if $y_1' \in R[x]$ too, then $y_1 R y_1'$ (Euclidean, from $x R y_1$ and $x R y_1'$), and fact 3 with $t = x$, $u = y_1$, $v = y_1'$ gives $R[y_1'] = R[y_1]$.
- *$R[x] \subseteq S$:* by fact 2, since $x R y_1$.
- *Every element at distance $\geq 2$ from $x$ lies in $S$:* take a chain $x R z_1 R z_2 R \dots R z_k$ with $k \geq 2$. By fact 3, $R[z_1] = R[z_2] = \dots = R[z_{k-1}]$, and $R[z_1] = S$ by the first bullet. Hence $z_k \in R[z_{k-1}] = S$.
- *$S \subseteq R^{+}[x]$:* every element of $S = R[y_1]$ is reached by the chain $x R y_1 R \cdot$.

Therefore $R^{+}[x] = S = R[y_1]$, which is universal by fact 1. $\blacksquare$

**Proof of 14.1.** By 14.2, $R$ restricted to $R^{+}[x]$ is universal, so every $s \in R^{+}[x]$ satisfies $s R s$ with $s \in R^{+}[x]$; hence the restriction is serial. (If $R^{+}[x] = \emptyset$, seriality holds vacuously.) $\blacksquare$

*Remark.* On the whole set $X$ a Euclidean relation need not be universal: $R = \{(x, y), (y, y)\}$ on $\{x, y\}$ is Euclidean but $(x, x) \notin R$. On $R^{+}[x] = \{y\}$, however, it is $\{(y, y)\}$, which is universal. The claim was also checked by computer for all 306 Euclidean relations on a 4-element set.

## Exercise 14

**Method.** Two words $u, v$ are in the same class exactly when no "continuation" $z$ separates them ($uz \in L$ but $vz \notin L$, or vice versa). In practice we describe a finite automaton (DFA) that recognises $L$, take its states as candidate classes (the class of $u$ is the set of words that lead to the same state), and then show that any two different states are separated by some $z$. The **dead class** collects the words $u$ for which no $z$ gives $uz \in L$.

Write $\Sigma = \{0, 1\}$ for (a) to (f), $\Sigma = \{0, 1, 2\}$ for (g), and $\Sigma = \{a, b\}$ for (h). All the indices below were also confirmed by computer (by comparing the behaviour of all short words on all short continuations; for (h) on the smaller version with 100 replaced by 3 and by 5, giving $8$ and $12 = 2 \cdot 5 + 2$).

### (a) $L = \{0^m 1 0^k : k, m \geq 1\}$

| class | words |
|---|---|
| $C_1$ | $\{\varepsilon\}$ |
| $C_2$ | $0^m$, $m \geq 1$ |
| $C_3$ | $0^m 1$, $m \geq 1$ |
| $C_4$ | $0^m 1 0^k$, $k, m \geq 1$ (that is, $L$ itself) |
| $C_5$ | everything else (dead) |

Separation: $C_4$ is the only class in $L$ (separated from all others by $z = \varepsilon$); $z = 10$ accepts from $C_2$ but not from $C_1, C_3$; $z = 0$ accepts from $C_3$ but not from $C_1$; and $C_1$ is not dead ($010 \in L$). **Index 5.**

### (b) $L = \{0 1^k 0^m : k, m \geq 1\}$

Classes: $\{\varepsilon\}$; $\{0\}$; $\{0 1^k : k \geq 1\}$; $L$ itself; the dead class (all words not a prefix of a word in $L$, e.g. $1$, $00$, $010 1$).
Separation: $L$ by $z = \varepsilon$; $\{01^k\}$ by $z = 0$; $\{0\}$ by $z = 10$ (then $010 \in L$, while $\varepsilon \cdot 10 = 10 \notin L$); $\{\varepsilon\}$ is not dead ($010 \in L$). **Index 5.**

### (c) $L = \{0^k 1^m 0 : k, m \geq 1\}$

Classes: $\{\varepsilon\}$; $\{0^k : k \geq 1\}$; $\{0^k 1^m : k, m \geq 1\}$; $L$ itself (every nonempty continuation leads to the dead class); dead.
Separation: $L$ by $\varepsilon$; $\{0^k1^m\}$ by $z = 0$; $\{0^k\}$ by $z = 10$; $\{\varepsilon\}$ by $z = 010$ (not dead). **Index 5.**

### (d) $L = \{0\} \cup 1\{0,1\}^*$ (binary numbers without leading zeros)

| class | words |
|---|---|
| $\{\varepsilon\}$ | the empty word |
| $\{0\}$ | the number zero: in $L$, but any continuation is out |
| $1\{0,1\}^*$ | in $L$, and stays in $L$ after any continuation |
| $0\{0,1\}^{+}$ | dead (leading zero) |

Separation: $\varepsilon$ is not in $L$ (unlike $\{0\}$ and $1\{0,1\}^*$) and is not dead; $\{0\}$ and $1\{0,1\}^*$ are separated by $z = 0$ ($00 \notin L$, $10 \in L$). **Index 4.**

### (e) even number of 1s and even number of 0s

The class of $w$ depends only on the pair (parity of the number of 0s, parity of the number of 1s). Four classes:

$$
(\text{even}, \text{even}) = L,\quad (\text{even}, \text{odd}),\quad (\text{odd}, \text{even}),\quad (\text{odd}, \text{odd}).
$$

They are pairwise separated: from a word with parities $(p, q)$, the continuation $0^{p}1^{q}$ (with $p, q \in \{0,1\}$) leads into $L$, and it does so from no other class. There is no dead class. **Index 4.**

### (f) nonempty words in which 0s and 1s alternate

Classes: $\{\varepsilon\}$; nonempty alternating words ending in $0$; nonempty alternating words ending in $1$; dead (words containing $00$ or $11$).
Separation: $\varepsilon \notin L$, while both "alternating" classes are in $L$; "ending in 0" and "ending in 1" are separated by $z = 0$ (gives $\dots 00$, dead) versus $\dots 10$ (alternating). **Index 4.**

### (g) $L = \{0^n 2 0 1^m 0\} \cup \{0^n 2 1 0^m 1\}$, $n, m \geq 0$, $\Sigma = \{0,1,2\}$

Minimal automaton (missing transitions go to the dead state $D$):

| state (class) | words in the class | on 0 | on 1 | on 2 |
|---|---|---|---|---|
| $q_0$ | $0^n$ (incl. $\varepsilon$) | $q_0$ | $D$ | $q_1$ |
| $q_1$ | $0^n 2$ | $q_2$ | $q_3$ | $D$ |
| $q_2$ | $0^n 2 0 1^m$ | $q_4$ | $q_2$ | $D$ |
| $q_3$ | $0^n 2 1 0^m$ | $q_3$ | $q_4$ | $D$ |
| $q_4$ | $L$ (accepting) | $D$ | $D$ | $D$ |
| $D$ | all other words | $D$ | $D$ | $D$ |

Separation: $q_4$ by $\varepsilon$; $q_2$ by $z = 0$; $q_3$ by $z = 1$; $q_1$ by $z = 00$ (from $q_0$, $00$ gives $0^{n+2}$, not in $L$); $q_0$ is not dead ($200 \in L$). **Index 6.**

### (h) $L = \{a^m b^n : 100 \geq m \geq n \geq 1\}$

- **$a^m$ for $m = 0, 1, \dots, 100$:** 101 different classes. For $m < m'$ the continuation $z = b^{m'}$ separates them: $a^{m'} b^{m'} \in L$, but $a^m b^{m'} \notin L$ (more $b$s than $a$s). (Here $a^0 = \varepsilon$.)
- **$a^m b^n$ with $1 \leq n \leq m \leq 100$:** such a word is in $L$, and $a^m b^n z \in L$ iff $z = b^j$ with $j \leq m - n$. So the class depends only on the "remaining budget" $r = m - n \in \{0, 1, \dots, 99\}$: 100 classes, separated from each other by $z = b^{r}$, and from the $a^m$ classes by $z = \varepsilon$.
- **The dead class:** all other words ($a^{101}\dots$, words starting with $b$, words with $a$ after $b$, words with more $b$s than $a$s).

**Index $101 + 100 + 1 = 202$.**

### Summary

| | (a) | (b) | (c) | (d) | (e) | (f) | (g) | (h) |
|---|---|---|---|---|---|---|---|---|
| index of $R_L$ | 5 | 5 | 5 | 4 | 4 | 4 | 6 | 202 |
