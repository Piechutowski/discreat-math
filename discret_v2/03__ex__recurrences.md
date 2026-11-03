# Discrete Mathematics (dr Popieluch): Exercises 3, Recurrences

> Translated from `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`, chapter 3 (pages 5 to 7).

> **Notes on the original layout:**
> - Some parts are printed in very light grey in the original (apparently switched off for this year). They are kept here and marked *(greyed out in the original)*.
> - Parts printed in red in the original (the teacher's emphasis) are shown in **bold**.
> - The teacher alternates between *Zadanie* (Exercise) and *Pytanie* (Question); that distinction is kept.
> - Worked solutions: `03__sol__recurrences.md`.

## Useful formulas

$$
1 + 2 + 3 + \cdots + n = \frac{n(n+1)}{2}, \qquad n \in \mathbb{N}
$$

$$
ar^0 + ar^1 + ar^2 + ar^3 + \cdots + ar^{n-1} = a\left(\frac{1 - r^n}{1 - r}\right), \qquad \text{for } n \in \mathbb{N},\ r \neq 1.
$$

## Exercise 1: Number of operations of an algorithm

A certain computer algorithm performs twice as many operations when it is run with input data of size $k$ as when it is run with input data of size $k - 1$ (where $k \geq 1$). When the algorithm is run with input data of size $1$, it performs $7$ operations.

- (i) Find the recurrence equation for the number of operations **$p_n$** for input data of size $n$.
- (ii) Find the explicit form of this relation by the iteration method.
- (iii) Prove the correctness of the explicit form by mathematical induction. *(greyed out in the original)*

## Exercise 2.1: Number of edges in the Koch curve

Find a recursive formula for the number of edges $K_n$ in the $n$-th iteration of the Koch curve. Its first four iterations are shown below.

![[v2ex03_p05_koch-curve.svg|680]]

- (i) Find the recurrence equation for this relation.
- (ii) Find the explicit form of this relation by the iteration method.

## Exercise 2.2: Number of edges in a complete graph

Find a recursive formula for the number $\kappa_n$ of edges in the complete graph $K_n$, where $n$ denotes the number of vertices. A complete graph is a graph (without loops) in which every vertex is joined by one and only one edge to every other vertex. The first $5$ complete graphs are shown below:

![[v2ex03_p05_complete-graphs.svg|680]]

(The items are numbered (iii) to (v) in the original.)

- (iii) Find the recurrence equation for this relation.
- (iv) Find the explicit form of this relation by the iteration method.
- (v) Prove the correctness of the explicit form by mathematical induction. *(greyed out in the original)*

## Exercise 3.1

In how many ways can a set be divided into **two** non-empty sets? Find the recurrence equation for the number $p_n$ of such partitions of an $n$-element set, then find the explicit form of this relation by the iteration method *(the rest of the sentence is greyed out in the original:)* and prove its correctness by mathematical induction. $p_1 = 0,\ p_2 = 1,\ p_n = 2p_{n-1} + 1$.

- (i) Find the recurrence equation for this relation.
- (ii) Find the explicit form of this relation by the iteration method.
- (iii) Prove the correctness of the explicit form by mathematical induction. *(greyed out in the original)*

## Exercise 3.2

In how many ways can a set be divided into **three** non-empty sets?

- (i) Find the recurrence equation for the number $p_n$ of such partitions of an $n$-element set. (N.B. the *explicit formula* for the partition into two non-empty subsets may be useful.)
- (ii) Find the explicit form of this relation by the iteration method.

## Exercise 4

We have a box of size $2 \times n$. We want to place $1 \times 2$ domino tiles in it so that there are no empty spaces and the box is exactly filled (covered) by the tiles (the tiles are blank, with no dots painted on them). In how many ways can we do this? **Find a recursive formula for $k_n$: the number of ways in which we can place the domino tiles in a box of size $2 \times n$.** One of the possible arrangements for $n = 12$, i.e. $2 \times 12$, is shown below.

![[v2ex03_p06_domino-2x12.svg|460]]

## Exercise 5

This is similar to the previous exercise, except that this time we have not only tiles of size $1 \times 2$ but also tiles of size $2 \times 2$. An example arrangement for $n = 12$, i.e. $2 \times 12$, is shown below.

![[v2ex03_p06_domino-squares-2x12.svg|460]]

## Question 6

Find the explicit formula by the iteration method for $a_k = a_{k-1} + k$ for $k > 0$, where $a_0 = 4$.

## Exercise 7

Find the explicit formula by the iteration method for $s_k = s_{k-1} + 2k$ for $k \geq 0$, where $s_0 = 3$.

## Question 8

Find the explicit formula by the iteration method for $a_k = 3a_{k-1} + 2$ for $k > 0$, where $a_0 = 1$.

## Question 8.1

Find the explicit formula by the iteration method for $a_k = 5a_{k-1} + 3$ for $k > 0$, where $a_0 = 1$.

## Exercise 9

Find the explicit formula for $t_n$ by the iteration method: $t_0 = 1$, $t_n = t_{n-1} + 3^{n-1}$ for $n \geq 1$.

## Exercise 10

Find the explicit formula by the iteration method for $c_k = 2c_{k-1} - 1$ for $k \geq 0$, where $c_0 = 1$.

## Question 11

Find the explicit formula, by any method, for the recursive formula

$$
b_k = 7b_{k-1} - 10b_{k-2}, \quad \text{for } k \geq 2, \text{ where } b_0 = 2,\ b_1 = 2.
$$

## Exercise 12

Find the explicit formula for $b_k = 4b_{k-1} - 4b_{k-2}$ for $k \geq 2$, where $b_0 = 1$, $b_1 = 3$.

## Exercise 13

Find the explicit formula for $a_k = 2a_{k-1} + 3a_{k-2}$ for $k \geq 2$, where $a_0 = 1$, $a_1 = 2$.

## Exercise 14

In how many different ways $s_n$ can one climb a staircase made of $n$ steps, if at each stride one can climb $1$ or $2$ steps? Give a recursive formula for $s_n$.

## 15

**Let $p_n$ be the number of all subsequences of the sequence $a_1 a_2 a_3 a_4 \ldots a_{n-1} a_n$, where $a_i \neq a_j$ for all $i \neq j$. It should also be added that the empty sequence $\varepsilon$, of length zero, is a subsequence of every sequence.**

## Exercise 16

Let $\Sigma = \{a, b, c\}$. We are interested in the number $s_n$ of words of length $n$ that do not contain the string $aa$. First find $s_1$, $s_2$, $s_3$, and then find a recurrence equation for $s_n$. Repeat this question for $\Sigma = \{a, b, c, d\}$.

## Exercise 17

Let $\Sigma = \{a, b, c\}$. We are interested in the number $s_n$ of words of length $n$ that do not contain the string $ab$. First find $s_1$, $s_2$, $s_3$, and then find a recurrence equation for $s_n$. Repeat this question for $\Sigma = \{a, b, c, d\}$.

## Exercise 18

**(i) Let $\Sigma = \{a, b\}$. We are interested in the number $s_n$ of words of length $n$ that contain an even number of the symbol $a$. First find $s_1$, $s_2$, $s_3$, and then find a recurrence equation for $s_n$.**

**(ii) Repeat for $\Sigma = \{a, b, c\}$.**

## Exercise 19*

Let $\Sigma = \{1, 2, 3, 4\}$. We are interested in the number $s_n$ of words of length $n$ that do not contain the string $344$. First find $s_1$, $s_2$, $s_3$, and then find a recurrence equation for $s_n$.

## Answers given in the sheet

The sheet (page 7) gives two answers as excerpts from an English textbook (the excerpts refer to the book's own numbering, e.g. formula (5.8.12)).

**Exercise 12 (answer)**

> Now substitute $C = 1$ and $D = \frac{1}{2}$ into formula (5.8.12) to conclude that
>
> $$b_n = 2^n + \frac{1}{2}n2^n = 2^n\left(1 + \frac{n}{2}\right) \qquad \text{for all integers } n \geq 0.$$

**Exercise 13 (answer)**

> a. If for all $k > 2$, $t^k = 2t^{k-1} + 3t^{k-2}$ and $t \neq 0$ then $t^2 = 2t + 3$ [by dividing by $t^{k-2}$], and so $t^2 - 2t - 3 = 0$. But $t^2 - 2t - 3 = (t - 3)(t + 1)$; hence $t = 3$ or $t = -1$.

(The excerpt for Exercise 13 stops at the characteristic roots; the full solution is in `03__sol__recurrences.md`.)
