# Discrete Mathematics (dr Popieluch): Solutions 4a, Proof Methods

> Worked solutions written by Claude, not by the teacher. Check them against your class notes.

> Solutions to the exercises in `04a__ex__proof-methods.md` (chapter 4 "Proof methods" of `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`).

> **Convention.** Whether $0 \in \mathbb{N}$ differs between courses. The proofs below start the induction at $n = 0$ where the statement makes sense there (this also covers the case $\mathbb{N} = \{1, 2, \ldots\}$, since a statement proven for all $n \geq 0$ holds for all $n \geq 1$). Where $n = 0$ matters, it is pointed out.

**Scheme of a proof by induction.** To prove $P(n)$ for all $n \geq n_0$:

1. *Base:* show $P(n_0)$.
2. *Inductive step:* assume $P(n)$ for an arbitrary $n \geq n_0$ (the *inductive hypothesis*, IH) and derive $P(n+1)$.

## 1. Proofs by mathematical induction

### a) Exercises from the notebook

These refer to the exercises done in class; there is nothing to solve here.

### b) $3 \mid n^3 - n$

*Base* $n = 0$: $0^3 - 0 = 0 = 3 \cdot 0$. (For $n = 1$: $1 - 1 = 0$ as well.)

*Step.* Assume $3 \mid n^3 - n$. Then

$$
(n+1)^3 - (n+1) = n^3 + 3n^2 + 3n + 1 - n - 1 = \underbrace{(n^3 - n)}_{\text{divisible by 3 (IH)}} + 3(n^2 + n),
$$

a sum of two multiples of $3$. $\square$

*Direct proof (the hint in the sheet):* $n^3 - n = (n-1)n(n+1)$ is a product of three consecutive integers, and among any three consecutive integers one is divisible by $3$.

### c) $6 \mid 7^n - 1$

*Base* $n = 0$: $7^0 - 1 = 0$. ($n = 1$: $6$.)

*Step.* Assume $7^n - 1 = 6m$. Then

$$
7^{n+1} - 1 = 7 \cdot 7^n - 7 + 6 = 7(7^n - 1) + 6 = 7 \cdot 6m + 6 = 6(7m + 1). \qquad \square
$$

### d) $3 \mid 2^{2n} - 1$

Note $2^{2n} = 4^n$.

*Base* $n = 0$: $4^0 - 1 = 0$. ($n = 1$: $3$.)

*Step.* Assume $4^n - 1 = 3m$. Then

$$
4^{n+1} - 1 = 4(4^n - 1) + 3 = 4 \cdot 3m + 3 = 3(4m + 1). \qquad \square
$$

### e) $10 \mid 3^n + 7^n$ for odd $n$

Here the induction runs over odd numbers only: from $n$ to $n + 2$.

*Base* $n = 1$: $3 + 7 = 10$.

*Step.* Assume $3^n + 7^n = 10m$ for some odd $n$. Then

$$
3^{n+2} + 7^{n+2} = 9 \cdot 3^n + 49 \cdot 7^n = 9(3^n + 7^n) + 40 \cdot 7^n = 90m + 40 \cdot 7^n = 10(9m + 4 \cdot 7^n). \qquad \square
$$

(Equivalently, write $n = 2j + 1$ and do ordinary induction on $j \geq 0$.)

### f) An $n$-element set has $2^n$ subsets

*Base* $n = 0$: the empty set has exactly one subset, $\emptyset$, and $2^0 = 1$.

*Step.* Assume every $n$-element set has $2^n$ subsets, and let $A = \{a_1, \ldots, a_n, a_{n+1}\}$, $A' = \{a_1, \ldots, a_n\}$. The subsets of $A$ split into two disjoint groups:

- those **not** containing $a_{n+1}$: exactly the subsets of $A'$, so $2^n$ of them (IH);
- those **containing** $a_{n+1}$: of the form $X \cup \{a_{n+1}\}$ with $X \subseteq A'$, and $X \mapsto X \cup \{a_{n+1}\}$ is a bijection, so again $2^n$.

Together $2^n + 2^n = 2^{n+1}$. $\square$

### g) Every sum $n \geq 4$ can be paid with 2 and 5 grosz coins

*Base* $n = 4$: $4 = 2 + 2$.

*Step.* Assume $n \geq 4$ can be paid with 2s and 5s. Take such a payment.

- If it uses at least one **5**, replace one 5 by three 2s: the total grows by $6 - 5 = 1$, giving $n + 1$.
- If it uses **no** 5, it consists only of 2s, and since $n \geq 4$ there are at least two of them. Replace two 2s by one 5: the total grows by $5 - 4 = 1$.

Either way $n + 1$ can be paid. $\square$

(Note: $n = 1$ and $n = 3$ cannot be paid, so the bound $n \geq 4$ is really needed; $n = 2$ works but $3$ does not, which is why the induction cannot start at $2$.)

### h) Finding the light counterfeit among $3^n$ coins in $n$ weighings

Let $P(n)$: among $3^n$ coins, one of which is lighter, the light coin can be found with $n$ weighings.

*Base* $n = 1$: three coins. Put one coin on each pan. If one pan is lighter, its coin is fake; if they balance, the fake is the third coin. One weighing.

(One can even start at $n = 0$: one coin, it is the fake, zero weighings.)

*Step.* Assume $P(n)$ and take $3^{n+1}$ coins. Split them into three groups $A$, $B$, $C$ of $3^n$ coins each and put $A$ on the left pan and $B$ on the right pan:

![[v2sol04a_p07_coin-weighing.svg|520]]

- If one pan is lighter, the fake is in that group.
- If the pans balance, $A$ and $B$ consist of genuine coins only, so the fake is in $C$.

After **one** weighing we know a group of $3^n$ coins that contains the fake; by the IH, $n$ more weighings find it. In total $n + 1$ weighings. $\square$

### i) $\sum_{k=1}^{n}(2k - 1) = n^2$

*Base* $n = 1$: $2 \cdot 1 - 1 = 1 = 1^2$.

*Step.* Assume $1 + 3 + \cdots + (2n - 1) = n^2$. Then

$$
\sum_{k=1}^{n+1}(2k - 1) = n^2 + \big(2(n+1) - 1\big) = n^2 + 2n + 1 = (n+1)^2. \qquad \square
$$

**The similar example** $2 + 6 + 10 + \cdots + (4n - 2) = 2n^2$: each term is twice the corresponding odd number, $4k - 2 = 2(2k - 1)$, so the sum equals $2n^2$ by what we just proved. Directly by induction: base $2 = 2 \cdot 1^2$; step $2n^2 + \big(4(n+1) - 2\big) = 2n^2 + 4n + 2 = 2(n+1)^2$.

### j) $\sum_{k=1}^{n} k \cdot k! = (n+1)! - 1$

*Base* $n = 1$: $1 \cdot 1! = 1 = 2! - 1$.

*Step.* Assume the formula for $n$. Then

$$
\sum_{k=1}^{n+1} k \cdot k! = (n+1)! - 1 + (n+1)(n+1)! = (n+1)!\,(1 + n + 1) - 1 = (n+2)(n+1)! - 1 = (n+2)! - 1. \qquad \square
$$

### k) $2^n > 2n$ for $n > 2$

*Base* $n = 3$: $8 > 6$.

*Step.* Assume $2^n > 2n$ with $n \geq 3$. Then

$$
2^{n+1} = 2 \cdot 2^n > 2 \cdot 2n = 4n = 2n + 2n \geq 2n + 2 = 2(n+1),
$$

because $2n \geq 2$ for $n \geq 1$. $\square$

### l) $2^n < n!$ for $n > 3$

*Base* $n = 4$: $16 < 24$.

*Step.* Assume $2^n < n!$ with $n \geq 4$. Then

$$
2^{n+1} = 2 \cdot 2^n < 2 \cdot n! < (n+1) \cdot n! = (n+1)!,
$$

because $2 < n + 1$. $\square$

(For $n = 1, 2, 3$ the inequality fails: $2 \geq 1$, $4 \geq 2$, $8 \geq 6$.)

### l) (second) $3^n > 2n + 1$ for $n > 1$

*Base* $n = 2$: $9 > 5$.

*Step.* Assume $3^n > 2n + 1$ with $n \geq 2$. Then

$$
3^{n+1} = 3 \cdot 3^n > 3(2n + 1) = 6n + 3 > 2n + 3 = 2(n+1) + 1. \qquad \square
$$

(For $n = 1$ we get equality $3 = 3$, which is why the sheet requires $n > 1$.)

### n) Tower of Hanoi: the minimum is $2^n - 1$ moves

Let $h_n$ be the minimum number of moves for $n$ disks (rules: move one disk at a time, never put a larger disk on a smaller one).

**Claim 1: $h_n \leq 2h_{n-1} + 1$.** Move the top $n - 1$ disks to the spare peg ($h_{n-1}$ moves), move the largest disk to the target peg ($1$ move), move the $n - 1$ disks onto it ($h_{n-1}$ moves).

**Claim 2: $h_n \geq 2h_{n-1} + 1$.** The largest disk must move at least once. At the moment of its *first* move, all the other $n - 1$ disks must be stacked on the third peg (they cannot be on the largest disk, nor on the peg it moves to), and getting them there took at least $h_{n-1}$ moves. After its *last* move the largest disk sits on the target peg, and the $n - 1$ smaller disks still have to be moved onto it, at least $h_{n-1}$ more moves. So at least $h_{n-1} + 1 + h_{n-1}$ moves.

Hence $h_1 = 1$ and $h_n = 2h_{n-1} + 1$.

**Induction for $h_n = 2^n - 1$.** *Base:* $h_1 = 1 = 2^1 - 1$. *Step:* if $h_n = 2^n - 1$ then $h_{n+1} = 2(2^n - 1) + 1 = 2^{n+1} - 1$. $\square$

(One can also start at $h_0 = 0 = 2^0 - 1$.)

### o) $\sum_{k=1}^{n}(8k - 5) = 4n^2 - n$

*Base* $n = 1$: $8 - 5 = 3 = 4 - 1$.

*Step.* Assume the formula for $n$. Then

$$
\sum_{k=1}^{n+1}(8k - 5) = 4n^2 - n + 8(n+1) - 5 = 4n^2 + 7n + 3,
$$

and $4(n+1)^2 - (n+1) = 4n^2 + 8n + 4 - n - 1 = 4n^2 + 7n + 3$. They agree. $\square$

### p) $\prod_{k=2}^{n}\left(1 - \frac{1}{k}\right) = \frac{1}{n}$ for $n \geq 2$

*Base* $n = 2$: $1 - \frac{1}{2} = \frac{1}{2}$.

*Step.* Assume the formula for $n$. Then

$$
\prod_{k=2}^{n+1}\left(1 - \frac{1}{k}\right) = \frac{1}{n}\left(1 - \frac{1}{n+1}\right) = \frac{1}{n} \cdot \frac{n}{n+1} = \frac{1}{n+1}. \qquad \square
$$

(Directly: the product is $\frac{1}{2} \cdot \frac{2}{3} \cdot \frac{3}{4} \cdots \frac{n-1}{n}$, which telescopes to $\frac{1}{n}$.)

### r) $\prod_{k=2}^{n}\left(1 - \frac{1}{k^2}\right) = \frac{n+1}{2n}$ for $n \geq 2$

*Base* $n = 2$: $1 - \frac{1}{4} = \frac{3}{4} = \frac{2+1}{2 \cdot 2}$.

*Step.* Assume the formula for $n$. Using $1 - \frac{1}{(n+1)^2} = \frac{(n+1)^2 - 1}{(n+1)^2} = \frac{n(n+2)}{(n+1)^2}$:

$$
\prod_{k=2}^{n+1}\left(1 - \frac{1}{k^2}\right) = \frac{n+1}{2n} \cdot \frac{n(n+2)}{(n+1)^2} = \frac{n+2}{2(n+1)} = \frac{(n+1) + 1}{2(n+1)}. \qquad \square
$$

## 2. Proofs by any method

### a) $\binom{n}{2} = \frac{n(n-1)}{2}$

*Algebraically* (for $n \geq 2$):

$$
\binom{n}{2} = \frac{n!}{2!\,(n-2)!} = \frac{n(n-1)\,(n-2)!}{2\,(n-2)!} = \frac{n(n-1)}{2}.
$$

(For $n = 0, 1$ both sides are $0$.)

*Combinatorially:* choose an ordered pair of different elements: $n(n-1)$ ways. Each $2$-element subset $\{x, y\}$ arises from exactly two ordered pairs, $(x, y)$ and $(y, x)$, so there are $\frac{n(n-1)}{2}$ subsets. $\square$

### b) $\sum_{k=0}^{n}\binom{n}{k} = 2^n$

*Combinatorially:* $\binom{n}{k}$ counts the $k$-element subsets of an $n$-element set. Summing over all sizes $k = 0, \ldots, n$ counts every subset exactly once, and there are $2^n$ subsets (Exercise 1 f).

*Algebraically:* by the binomial theorem $(x + y)^n = \sum_{k=0}^{n}\binom{n}{k}x^k y^{n-k}$; put $x = y = 1$. $\square$

### c) If $3n + 2$ is even, then $n$ is even ($n \in \mathbb{Z}$)

*Proof by contraposition.* We prove the equivalent statement: if $n$ is odd, then $3n + 2$ is odd.

Let $n = 2m + 1$ with $m \in \mathbb{Z}$. Then $3n + 2 = 6m + 3 + 2 = 6m + 5 = 2(3m + 2) + 1$, which is odd. $\square$

(*Direct* alternative: if $3n + 2 = 2j$, then $n = 2j - 2 - 2n = 2(j - 1 - n)$ is even.)

### d) $n^2 + 3n + 2$ is not prime

Factor:

$$
n^2 + 3n + 2 = (n + 1)(n + 2).
$$

For $n \geq 1$ both factors are at least $2$, so the number is a product of two integers greater than $1$, hence it is not prime. $\square$

**Caveat:** if the course counts $0 \in \mathbb{N}$, the statement is **false** for $n = 0$: $0 + 0 + 2 = 2$, which is prime. So the statement holds for all $n \geq 1$.

### e) Pascal's rule $\binom{n}{k} = \binom{n-1}{k} + \binom{n-1}{k-1}$ (for $1 \leq k \leq n - 1$)

*Combinatorially.* Count the $k$-element subsets of $\{1, \ldots, n\}$ according to whether they contain the element $n$:

- subsets **without** $n$: $k$-element subsets of $\{1, \ldots, n-1\}$, so $\binom{n-1}{k}$;
- subsets **with** $n$: choose the other $k - 1$ elements from $\{1, \ldots, n-1\}$, so $\binom{n-1}{k-1}$.

*Algebraically.*

$$
\binom{n-1}{k} + \binom{n-1}{k-1}
= \frac{(n-1)!}{k!\,(n-1-k)!} + \frac{(n-1)!}{(k-1)!\,(n-k)!}
= \frac{(n-1)!\,\big[(n-k) + k\big]}{k!\,(n-k)!}
= \frac{n!}{k!\,(n-k)!} = \binom{n}{k}.
$$

(We brought both fractions to the common denominator $k!\,(n-k)!$: the first one is multiplied by $\frac{n-k}{n-k}$, the second by $\frac{k}{k}$.) $\square$

### f) $A \setminus B = A \setminus (A \cap B)$

We show $x \in A \setminus B \iff x \in A \setminus (A \cap B)$.

$$
\begin{aligned}
x \in A \setminus (A \cap B)
&\iff x \in A \ \wedge\ \sim(x \in A \wedge x \in B) \\
&\iff x \in A \ \wedge\ (x \notin A \vee x \notin B) && \text{(De Morgan)} \\
&\iff (x \in A \wedge x \notin A) \vee (x \in A \wedge x \notin B) && \text{(distributivity)} \\
&\iff \text{false} \vee (x \in A \wedge x \notin B) \\
&\iff x \in A \setminus B. \qquad \square
\end{aligned}
$$

### g) $(A \cap B) \cup (A \cap B^c) = A$

$$
(A \cap B) \cup (A \cap B^c) = A \cap (B \cup B^c) = A \cap U = A,
$$

using distributivity of $\cap$ over $\cup$ and $B \cup B^c = U$ (the universe). $\square$

*Element-wise:* if $x$ is in the left side, it is in $A$ in both cases. Conversely, if $x \in A$, then either $x \in B$ (so $x \in A \cap B$) or $x \notin B$ (so $x \in A \cap B^c$).

### h) De Morgan's laws for sets

**First law.**

$$
x \in (A \cup B)^c \iff \sim(x \in A \vee x \in B) \iff x \notin A \wedge x \notin B \iff x \in A^c \cap B^c.
$$

**Second law.**

$$
x \in (A \cap B)^c \iff \sim(x \in A \wedge x \in B) \iff x \notin A \vee x \notin B \iff x \in A^c \cup B^c.
$$

In both chains the middle step is De Morgan's law of propositional logic, $\sim(p \vee q) \equiv\ \sim p \wedge \sim q$ and $\sim(p \wedge q) \equiv\ \sim p \vee \sim q$ (checkable by a truth table). Since the sets have the same elements, they are equal. $\square$
