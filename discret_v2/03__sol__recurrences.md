# Discrete Mathematics (dr Popieluch): Solutions 3, Recurrences

> Worked solutions written by Claude, not by the teacher. Check them against your class notes.

> Solutions to the exercises in `03__ex__recurrences.md` (chapter 3 of `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`). All closed forms below were checked numerically against the recurrences, and the word counts in Exercises 16 to 19 against a brute-force enumeration.

## Exercise 1: Number of operations of an algorithm

**(i) Recurrence.** Doubling the input size by one step doubles the work, and size $1$ costs $7$ operations:

$$
p_1 = 7, \qquad p_n = 2p_{n-1} \quad \text{for } n \geq 2.
$$

**(ii) Iteration.**

$$
p_n = 2p_{n-1} = 2^2 p_{n-2} = 2^3 p_{n-3} = \cdots = 2^{n-1} p_1 = 7 \cdot 2^{n-1}.
$$

**Answer:** $\boxed{p_n = 7 \cdot 2^{n-1}}$ (so $7, 14, 28, 56, \ldots$).

**(iii) Induction.** Let $P(n)$ be the statement $p_n = 7 \cdot 2^{n-1}$.

- *Base* $n = 1$: $p_1 = 7 = 7 \cdot 2^0$.
- *Step:* assume $p_n = 7 \cdot 2^{n-1}$ for some $n \geq 1$. Then $p_{n+1} = 2p_n = 2 \cdot 7 \cdot 2^{n-1} = 7 \cdot 2^n$, which is $P(n+1)$. $\square$

## Exercise 2.1: Number of edges in the Koch curve

Going from one iteration to the next, every edge is cut into thirds and the middle third is replaced by two sides of a small equilateral triangle, so **every edge becomes $4$ edges** (in the picture: the green middle thirds disappear and two new edges appear in their place).

**(i) Recurrence.**

$$
K_1 = 3, \qquad K_n = 4K_{n-1} \quad \text{for } n \geq 2.
$$

**(ii) Iteration.**

$$
K_n = 4K_{n-1} = 4^2 K_{n-2} = \cdots = 4^{n-1} K_1 = 3 \cdot 4^{n-1}.
$$

**Answer:** $\boxed{K_n = 3 \cdot 4^{n-1}}$, so $K_1 = 3,\ K_2 = 12,\ K_3 = 48,\ K_4 = 192$.

## Exercise 2.2: Number of edges in a complete graph

**(iii) Recurrence.** To get $K_n$ from $K_{n-1}$ we add one new vertex and join it to each of the $n - 1$ old vertices:

$$
\kappa_1 = 0, \qquad \kappa_n = \kappa_{n-1} + (n - 1) \quad \text{for } n \geq 2.
$$

**(iv) Iteration.**

$$
\begin{aligned}
\kappa_n &= \kappa_{n-1} + (n-1) = \kappa_{n-2} + (n-2) + (n-1) = \cdots \\
&= \kappa_1 + 1 + 2 + \cdots + (n-1) = 0 + \frac{(n-1)n}{2}.
\end{aligned}
$$

**Answer:** $\boxed{\kappa_n = \dfrac{n(n-1)}{2} = \dbinom{n}{2}}$ (values $0, 1, 3, 6, 10$ for $K_1, \ldots, K_5$, as in the picture).

**(v) Induction.**

- *Base* $n = 1$: $\kappa_1 = 0 = \frac{1 \cdot 0}{2}$.
- *Step:* assume $\kappa_n = \frac{n(n-1)}{2}$. Then
  $$\kappa_{n+1} = \kappa_n + n = \frac{n(n-1)}{2} + \frac{2n}{2} = \frac{n(n+1)}{2} = \frac{(n+1)\big((n+1)-1\big)}{2}. \qquad \square$$

## Exercise 3.1: Partitions into two non-empty sets

Here a "division into two sets" means an unordered pair $\{X, Y\}$ with $X \cup Y = S$, $X \cap Y = \emptyset$, $X, Y \neq \emptyset$.

**(i) Recurrence.** Take a partition of $\{1, \ldots, n\}$ into two blocks and look at where element $n$ is.

- $n$ is **alone** in its block: the partition is $\{\{n\}, \{1, \ldots, n-1\}\}$. Exactly $1$ way (needs $n \geq 2$).
- $n$ is **not alone**: removing $n$ leaves a partition of $\{1, \ldots, n-1\}$ into two non-empty blocks ($p_{n-1}$ ways), and $n$ could have been in either of its $2$ blocks: $2p_{n-1}$ ways.

$$
p_1 = 0, \quad p_2 = 1, \qquad p_n = 2p_{n-1} + 1 \quad \text{for } n \geq 2.
$$

(This agrees with the formula in the sheet.)

**(ii) Iteration.**

$$
\begin{aligned}
p_n &= 2p_{n-1} + 1 \\
&= 2(2p_{n-2} + 1) + 1 = 2^2 p_{n-2} + 2 + 1 \\
&= 2^3 p_{n-3} + 2^2 + 2 + 1 \\
&\ \ \vdots \\
&= 2^{n-1} p_1 + \left(2^{n-2} + \cdots + 2 + 1\right) = 0 + \frac{2^{n-1} - 1}{2 - 1}.
\end{aligned}
$$

**Answer:** $\boxed{p_n = 2^{n-1} - 1}$ (values $0, 1, 3, 7, 15, \ldots$).

A direct check: there are $2^n$ subsets $X$; dropping $X = \emptyset$ and $X = S$ leaves $2^n - 2$ ordered choices $(X, S \setminus X)$, and each unordered pair is counted twice: $\frac{2^n - 2}{2} = 2^{n-1} - 1$.

**(iii) Induction.**

- *Base* $n = 1$: $p_1 = 0 = 2^0 - 1$.
- *Step:* if $p_n = 2^{n-1} - 1$, then $p_{n+1} = 2p_n + 1 = 2^n - 2 + 1 = 2^n - 1$. $\square$

## Exercise 3.2: Partitions into three non-empty sets

Write $q_n$ for the number of partitions of an $n$-element set into three non-empty blocks (to avoid clashing with $p_n$ from Exercise 3.1, which we reuse).

**(i) Recurrence.** Again look at element $n$:

- $n$ is **alone**: the other $n - 1$ elements form a partition into **two** blocks: $p_{n-1} = 2^{n-2} - 1$ ways (Exercise 3.1).
- $n$ is **not alone**: removing it leaves a partition of $n - 1$ elements into three blocks ($q_{n-1}$ ways) and $n$ was in one of the $3$ blocks: $3q_{n-1}$ ways.

$$
q_1 = q_2 = 0, \qquad q_n = 3q_{n-1} + 2^{n-2} - 1 \quad \text{for } n \geq 2.
$$

(Check: $q_3 = 0 + 2 - 1 = 1$, $q_4 = 3 + 4 - 1 = 6$, $q_5 = 18 + 8 - 1 = 25$.)

**(ii) Iteration.** Unrolling,

$$
q_n = 3^{n-1} q_1 + \sum_{j=2}^{n} 3^{\,n-j}\left(2^{\,j-2} - 1\right) = \sum_{j=2}^{n} 3^{\,n-j} 2^{\,j-2} \;-\; \sum_{j=2}^{n} 3^{\,n-j}.
$$

Both sums are geometric (use the formula from the top of the sheet):

$$
\sum_{j=2}^{n} 3^{\,n-j} 2^{\,j-2} = 3^{n-2} \sum_{i=0}^{n-2} \left(\tfrac{2}{3}\right)^i = 3^{n-2} \cdot \frac{1 - (2/3)^{n-1}}{1/3} = 3^{n-1} - 2^{n-1},
\qquad
\sum_{j=2}^{n} 3^{\,n-j} = \frac{3^{n-1} - 1}{2}.
$$

Hence

$$
q_n = 3^{n-1} - 2^{n-1} - \frac{3^{n-1} - 1}{2}.
$$

**Answer:** $\boxed{q_n = \dfrac{3^{n-1} - 2^{n} + 1}{2}}$ (values $0, 0, 1, 6, 25, 90, \ldots$). These are the Stirling numbers of the second kind $S(n, 3)$.

## Exercise 4: Domino tilings of a $2 \times n$ box

Look at the **right end** of the box. Either the last column is covered by one vertical domino, and the rest is any tiling of $2 \times (n-1)$; or the top-right cell is covered by a horizontal domino, which forces a second horizontal domino directly below it, and the rest is any tiling of $2 \times (n-2)$:

![[v2sol03_p06_domino-cases.svg|560]]

(The third row of the picture is only for Exercise 5.)

$$
k_1 = 1, \quad k_2 = 2, \qquad k_n = k_{n-1} + k_{n-2} \quad \text{for } n \geq 3.
$$

(Equivalently $k_0 = 1$, the empty box has one tiling.) This is the Fibonacci recurrence: $1, 2, 3, 5, 8, 13, \ldots$, i.e. $k_n = F_{n+1}$ with $F_1 = F_2 = 1$.

**Explicit form** (characteristic equation $t^2 = t + 1$, roots $\varphi = \frac{1+\sqrt{5}}{2}$, $\psi = \frac{1-\sqrt{5}}{2}$):

$$
k_n = \frac{1}{\sqrt{5}}\left(\varphi^{\,n+1} - \psi^{\,n+1}\right).
$$

For the box in the picture: $k_{12} = F_{13} = \mathbf{233}$.

## Exercise 5: Tilings with $1 \times 2$ and $2 \times 2$ tiles

Now there is a third possibility at the right end: a $2 \times 2$ square, which also leaves a $2 \times (n-2)$ box. So

$$
m_1 = 1, \quad m_2 = 3, \qquad m_n = m_{n-1} + 2m_{n-2} \quad \text{for } n \geq 3
$$

($m_2 = 3$: two vertical dominoes, two horizontal dominoes, or one square). Values: $1, 3, 5, 11, 21, 43, \ldots$

**Explicit form.** $t^2 = t + 2 \iff (t - 2)(t + 1) = 0$, roots $2$ and $-1$, so $m_n = C \cdot 2^n + D(-1)^n$. From $m_1 = 2C - D = 1$ and $m_2 = 4C + D = 3$: $C = \frac{2}{3}$, $D = \frac{1}{3}$.

$$
\boxed{m_n = \frac{2^{n+1} + (-1)^n}{3}}, \qquad m_{12} = \frac{8192 + 1}{3} = \mathbf{2731}.
$$

## Question 6

$a_k = a_{k-1} + k$, $a_0 = 4$:

$$
a_k = a_{k-1} + k = a_{k-2} + (k-1) + k = \cdots = a_0 + 1 + 2 + \cdots + k = 4 + \frac{k(k+1)}{2}.
$$

**Answer:** $\boxed{a_k = 4 + \dfrac{k(k+1)}{2}}$ (check: $a_1 = 5$, $a_2 = 7$, $a_3 = 10$).

## Exercise 7

The range "$k \geq 0$" in the sheet must mean $k \geq 1$ (for $k = 0$ the formula would need $s_{-1}$). With $s_0 = 3$:

$$
s_k = s_{k-1} + 2k = s_{k-2} + 2(k-1) + 2k = \cdots = s_0 + 2(1 + 2 + \cdots + k) = 3 + k(k+1).
$$

**Answer:** $\boxed{s_k = k^2 + k + 3}$ (check: $s_1 = 5$, $s_2 = 9$).

## Question 8

$a_k = 3a_{k-1} + 2$, $a_0 = 1$:

$$
\begin{aligned}
a_k &= 3a_{k-1} + 2 = 3^2 a_{k-2} + 3 \cdot 2 + 2 = 3^3 a_{k-3} + 3^2 \cdot 2 + 3 \cdot 2 + 2 = \cdots \\
&= 3^k a_0 + 2\left(3^{k-1} + \cdots + 3 + 1\right) = 3^k + 2 \cdot \frac{3^k - 1}{3 - 1} = 3^k + 3^k - 1.
\end{aligned}
$$

**Answer:** $\boxed{a_k = 2 \cdot 3^k - 1}$ (check: $1, 5, 17, 53$).

## Question 8.1

$a_k = 5a_{k-1} + 3$, $a_0 = 1$:

$$
a_k = 5^k a_0 + 3\left(5^{k-1} + \cdots + 5 + 1\right) = 5^k + 3 \cdot \frac{5^k - 1}{4} = \frac{4 \cdot 5^k + 3 \cdot 5^k - 3}{4}.
$$

**Answer:** $\boxed{a_k = \dfrac{7 \cdot 5^k - 3}{4}}$ (check: $1, 8, 43, 218$).

## Exercise 9

$t_0 = 1$, $t_n = t_{n-1} + 3^{n-1}$:

$$
t_n = t_0 + 3^0 + 3^1 + \cdots + 3^{n-1} = 1 + \frac{3^n - 1}{3 - 1}.
$$

**Answer:** $\boxed{t_n = \dfrac{3^n + 1}{2}}$ (check: $1, 2, 5, 14$).

## Exercise 10

As in Exercise 7 the range should be $k \geq 1$. With $c_0 = 1$:

$$
c_1 = 2 \cdot 1 - 1 = 1, \quad c_2 = 2 \cdot 1 - 1 = 1, \ \ldots
$$

By iteration, $c_k = 2^k c_0 - (2^{k-1} + \cdots + 2 + 1) = 2^k - (2^k - 1) = 1$.

**Answer:** $\boxed{c_k = 1 \text{ for all } k}$. (The starting value $1$ is exactly the fixed point of $x \mapsto 2x - 1$, so the sequence is constant.)

## Question 11

$b_k = 7b_{k-1} - 10b_{k-2}$, $b_0 = 2$, $b_1 = 2$. Characteristic equation:

$$
t^2 - 7t + 10 = 0 \iff (t - 2)(t - 5) = 0, \qquad t = 2 \text{ or } t = 5.
$$

So $b_k = C \cdot 2^k + D \cdot 5^k$, with

$$
b_0 = C + D = 2, \qquad b_1 = 2C + 5D = 2 \quad\Longrightarrow\quad D = -\tfrac{2}{3},\ C = \tfrac{8}{3}.
$$

**Answer:** $\boxed{b_k = \dfrac{8 \cdot 2^k - 2 \cdot 5^k}{3} = \dfrac{2^{k+3} - 2 \cdot 5^k}{3}}$ (check: $2, 2, -6, -62$; indeed $b_2 = 14 - 20 = -6$).

## Exercise 12

$b_k = 4b_{k-1} - 4b_{k-2}$, $b_0 = 1$, $b_1 = 3$. Characteristic equation $t^2 - 4t + 4 = (t - 2)^2 = 0$: a **double root** $t = 2$, so

$$
b_k = C \cdot 2^k + D \cdot k\,2^k.
$$

$b_0 = C = 1$; $b_1 = 2C + 2D = 3 \Rightarrow D = \frac{1}{2}$.

**Answer:** $\boxed{b_k = 2^k + \tfrac{1}{2}k\,2^k = 2^k\left(1 + \tfrac{k}{2}\right) = (k+2)\,2^{k-1}}$ (check: $1, 3, 8, 20, 48$). This agrees with the answer in the sheet.

## Exercise 13

$a_k = 2a_{k-1} + 3a_{k-2}$, $a_0 = 1$, $a_1 = 2$. As in the sheet's excerpt, $t^2 - 2t - 3 = (t - 3)(t + 1) = 0$, so $t = 3$ or $t = -1$ and

$$
a_k = C \cdot 3^k + D(-1)^k.
$$

$a_0 = C + D = 1$, $a_1 = 3C - D = 2 \Rightarrow 4C = 3$, so $C = \frac{3}{4}$, $D = \frac{1}{4}$.

**Answer:** $\boxed{a_k = \dfrac{3^{k+1} + (-1)^k}{4}}$ (check: $1, 2, 7, 20, 61$).

## Exercise 14: Climbing stairs

Look at the **last stride**: it covers either $1$ step (before it we climbed $n - 1$ steps, in $s_{n-1}$ ways) or $2$ steps (before it, $s_{n-2}$ ways).

$$
s_1 = 1, \quad s_2 = 2, \qquad s_n = s_{n-1} + s_{n-2} \quad \text{for } n \geq 3.
$$

This is the same recurrence as in Exercise 4 (a vertical domino is a $1$-step stride, a pair of horizontal dominoes is a $2$-step stride), so $s_n = F_{n+1}$: $1, 2, 3, 5, 8, 13, \ldots$

## 15: Subsequences of a sequence with distinct terms

The sheet does not state the question explicitly; the natural task is to find a recurrence (and explicit form) for $p_n$.

A subsequence is obtained by deciding, for every term, whether to keep it or drop it. Because all terms are different, different decisions give different subsequences. Looking at the last term $a_n$:

- subsequences **without** $a_n$: exactly the subsequences of $a_1 \ldots a_{n-1}$, i.e. $p_{n-1}$;
- subsequences **with** $a_n$: a subsequence of $a_1 \ldots a_{n-1}$ followed by $a_n$, again $p_{n-1}$.

$$
p_0 = 1 \ (\text{only } \varepsilon), \qquad p_n = 2p_{n-1} \quad \Longrightarrow \quad \boxed{p_n = 2^n}.
$$

(If the terms were allowed to repeat, different choices could give the same subsequence and the count would be smaller; that is why the sheet requires $a_i \neq a_j$.)

## Exercise 16: Words without $aa$

**$\Sigma = \{a, b, c\}$.**

- $s_1 = 3$ (every single letter).
- $s_2 = 3^2 - 1 = 8$ (only $aa$ is forbidden).
- $s_3 = 27 - 5 = 22$: the words containing $aa$ are $aa\,?$ (3 words) and $?\,aa$ (3 words), with $aaa$ counted twice, so $3 + 3 - 1 = 5$.

**Recurrence.** Split the good words of length $n$ by the last letter.

- Last letter $b$ or $c$: any good word of length $n - 1$ in front: $2s_{n-1}$.
- Last letter $a$: the letter before it must not be $a$ (or there is no letter before it), so the word is (good word of length $n-2$) + ($b$ or $c$) + $a$: $2s_{n-2}$.

$$
s_0 = 1, \ s_1 = 3, \qquad s_n = 2s_{n-1} + 2s_{n-2} \quad (n \geq 2).
$$

Check: $s_2 = 6 + 2 = 8$, $s_3 = 16 + 6 = 22$, $s_4 = 44 + 16 = 60$.

**$\Sigma = \{a, b, c, d\}$.** The same argument with $3$ letters other than $a$:

$$
s_1 = 4, \quad s_2 = 15, \quad s_3 = 64 - 7 = 57, \qquad s_n = 3s_{n-1} + 3s_{n-2} \quad (n \geq 2,\ s_0 = 1).
$$

## Exercise 17: Words without $ab$

**$\Sigma = \{a, b, c\}$.**

- $s_1 = 3$, $s_2 = 9 - 1 = 8$.
- $s_3 = 27 - 6 = 21$: the bad words are $ab\,?$ (3) and $?\,ab$ (3), and no word of length $3$ is in both groups (that would need $b = a$).

**Recurrence.** Append any of the $3$ letters to a good word of length $n - 1$; that gives $3s_{n-1}$ words, and the only bad ones among them are those where we appended $b$ to a word ending in $a$. A good word of length $n - 1$ ending in $a$ is any good word of length $n - 2$ followed by $a$ (appending $a$ can never create $ab$), so there are $s_{n-2}$ of them.

$$
s_0 = 1, \ s_1 = 3, \qquad s_n = 3s_{n-1} - s_{n-2} \quad (n \geq 2).
$$

Check: $s_2 = 9 - 1 = 8$, $s_3 = 24 - 3 = 21$, $s_4 = 63 - 8 = 55$.

**$\Sigma = \{a, b, c, d\}$:**

$$
s_1 = 4, \quad s_2 = 15, \quad s_3 = 64 - 8 = 56, \qquad s_n = 4s_{n-1} - s_{n-2} \quad (n \geq 2,\ s_0 = 1).
$$

## Exercise 18: Words with an even number of $a$'s

**(i) $\Sigma = \{a, b\}$.** $s_1 = 1$ ($b$), $s_2 = 2$ ($bb$, $aa$), $s_3 = 4$ ($bbb$, $aab$, $aba$, $baa$).

A word of length $n$ with an even number of $a$'s is either an "even" word of length $n - 1$ followed by $b$ ($s_{n-1}$ words), or an "odd" word of length $n - 1$ followed by $a$ ($2^{n-1} - s_{n-1}$ words). So

$$
s_n = s_{n-1} + \left(2^{n-1} - s_{n-1}\right) = 2^{n-1}, \qquad \text{i.e. } s_1 = 1,\ \ s_n = 2s_{n-1} \ (n \geq 2).
$$

**Answer:** $\boxed{s_n = 2^{n-1}}$: exactly half of all words (the last letter can always be chosen to fix the parity).

**(ii) $\Sigma = \{a, b, c\}$.** $s_1 = 2$, $s_2 = 5$ ($bb, bc, cb, cc, aa$), $s_3 = 14$.

Now an even word of length $n$ is an even word of length $n - 1$ followed by $b$ or $c$ ($2s_{n-1}$), or an odd word of length $n - 1$ followed by $a$ ($3^{n-1} - s_{n-1}$):

$$
s_n = 2s_{n-1} + 3^{n-1} - s_{n-1} = s_{n-1} + 3^{n-1} \quad (n \geq 1,\ s_0 = 1).
$$

Iterating, $s_n = 1 + (1 + 3 + \cdots + 3^{n-1}) = 1 + \frac{3^n - 1}{2}$, so $\boxed{s_n = \dfrac{3^n + 1}{2}}$ (values $2, 5, 14, 41$). This is the same sequence as in Exercise 9.

## Exercise 19*: Words without $344$

$\Sigma = \{1, 2, 3, 4\}$.

- $s_1 = 4$, $s_2 = 16$ (the pattern has length $3$, nothing is forbidden yet).
- $s_3 = 64 - 1 = 63$ (only the word $344$ itself is bad).

**Recurrence.** Append any of the $4$ symbols to a good word of length $n - 1$: $4s_{n-1}$ words. The new word is bad exactly when the old word ended in $34$ and we appended $4$. Good words of length $n - 1$ ending in $34$ are exactly the words $w\,34$ with $w$ a good word of length $n - 3$ (adding $3$ and then $4$ cannot complete a $344$, because that would need a $4$ where the $3$ is). There are $s_{n-3}$ of them, hence

$$
s_0 = 1, \ s_1 = 4, \ s_2 = 16, \qquad s_n = 4s_{n-1} - s_{n-3} \quad (n \geq 3).
$$

Check: $s_3 = 64 - 1 = 63$, $s_4 = 252 - 4 = 248$ (directly: $256$ minus the $4 + 4$ words $344?$ and $?344$), $s_5 = 992 - 16 = 976$.
