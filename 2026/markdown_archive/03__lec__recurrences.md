# Discrete Mathematics (dr Popieluch): Recurrences (*Rekurencje*)

> Translated from `pdf_pl/02__recursion.pdf` (17 pages, typed lecture notes, WSB Merito Warsaw, lecturer dr Mariusz Popieluch).
> Subtitle of the original: *An introduction to recurrence relations* (*Wprowadzenie do zależności rekurencyjnych*).
> Polish terms are given in italics in parentheses, e.g. **characteristic equation** (*równanie charakterystyczne*), so you can match them with the original.
> A few slips in the formulas of the original are corrected here; each correction is marked with a *Translator's note*.
> The table of contents lists the method of generating functions, but the notes end (page 17) before that section.

## Table of contents

- Introduction
- **Recursive definitions, recurrence equations** (*definicje rekurencyjne, równania rekurencyjne*)
- "Recursive thinking" (*myślenie rekurencyjne*), that is, **finding a recurrence relation** for
  - parameters of processes and algorithms
  - properties of sequences and sets
- **Solving recurrence relations (equations)** (finding an explicit formula)
  - Explicit form (*forma jawna*), explicit formula (*wzór jawny*)
  - **The iteration method** (*metoda iteracyjna*)
  - **The method of characteristic equations** (*metoda równań charakterystycznych*)
  - The method of generating functions (*metoda funkcji tworzących*)

## Introduction

Recurrences are a powerful tool that permeates many areas of computer science and discrete mathematics. We will soon discover that the solutions of many programming problems, such as sorting, searching and even optimisation algorithms, are based on recursive structures and relations.

What is recursion? It is a technique in which the solution of a problem depends on the solutions of its smaller subproblems. In computer science we often meet programs or algorithms that "call themselves", and in this way break a complicated problem into pieces that are easier to solve. For example, recursive sorting algorithms such as quicksort (*szybkie sortowanie*) or merge sort (*sortowanie przez scalanie*) split the data set into smaller and smaller parts, until the individual pieces are so simple that sorting them is trivial.

But recursion is not only algorithms, it is also mathematics. In discrete mathematics recurrence relations let us model many problems, from counting subsets, through population growth, to the analysis of algorithms. One of our main goals will be to understand how to write such relations down and how to find their solutions using various methods.

## Recurrence relation (*relacja (zależność) rekurencyjna*)

**Definition.** A **recurrence relation** (*relacja rekurencyjna*) is an equation that expresses each element of a sequence as a function of the preceding elements. More precisely, in the case where only the immediately preceding element is taken into account, a recurrence relation has the form

$$
a_n = \varphi(n, a_{n-1}) \quad \text{for } n > 0,
$$

where $\varphi\colon \mathbb{N} \times X \longrightarrow X$ is a function and $X$ is the set to which the elements of the sequence belong. For any $a_0 \in X$ this definition uniquely determines a sequence with $a_0$ as its first element, called the **initial value** (*wartość początkowa*), or initial condition (*warunek początkowy*), or boundary condition (*warunek brzegowy*). This defines a recurrence relation of the **first order** (*pierwszego rzędu*).

**Example.** $a_n = 2a_{n-1} + 3n$, $a_0 = 1$, where $\varphi\colon \mathbb{N} \times \mathbb{N} \longrightarrow \mathbb{N}$.

$$
a_1 = 2 + 3 = 5, \qquad a_2 = 10 + 6 = 16, \qquad \dots
$$

**Example.** The *factorial* sequence (*ciąg silnia*) $1, 1, 2, 6, 24, 120, 720, \dots$ can be defined recursively as follows:

| | | |
|---|---|---|
| (P) | $S_0 = 1$, | initial / boundary condition (*warunek początkowy/brzegowy*) |
| (R) | $S_n = n \cdot S_{n-1}$ for $n \in \mathbb{N}$. | recurrence equation (*równanie rekurencyjne*) |

It is easy to modify this definition to obtain sequences starting from a term with an index higher than $1$. A recurrence relation **of order $k$** (*rzędu $k$*) has the form

$$
a_n = \varphi(n, a_{n-1}, a_{n-2}, \dots, a_{n-k}) \quad \text{for } n \geq k,
$$

where $\varphi\colon \mathbb{N} \times X^k \longrightarrow X$ is a function that takes into account $k$ consecutive elements of the sequence. In this case $k$ initial values are needed to define the sequence.

**Example.** $a_n = 3na_{n-1} + 5a_{n-2} - 2a_{n-3} + 7n^2 a_{n-4} - n^3$,
$a_0 = 0,\ a_1 = 1,\ a_2 = 1,\ a_3 = 2$, where $\varphi\colon \mathbb{N} \times \mathbb{N}^4 \longrightarrow \mathbb{N}$.

**Example.** The *Fibonacci* sequence: $1, 1, 2, 3, 5, 8, 13, 21, 34, 55, \dots$

| | | |
|---|---|---|
| (P) | $F_0 = F_1 = 1$ | (initial conditions) |
| (R) | $F_n = F_{n-1} + F_{n-2}$ | (recurrence equation) |

**Example.** Linear non-homogeneous recurrence equations (*liniowe niejednorodne równania rekurencyjne*) have the following form:

$$
x_n = c_1 x_{n-1} + c_2 x_{n-2} + \dots + c_k x_{n-k} + f(n) + b,
$$

where $c_1, c_2, \dots, c_k$ are real numbers, $f(n)$ is a function of $n$ independent of the earlier terms of the sequence, and $b$ is a free term (*wyraz wolny*), i.e. a constant. In our lecture we will focus mainly on **first-order non-homogeneous** linear recurrence equations and on **second-order homogeneous linear recurrence equations with constant coefficients** (*jednorodne drugiego rzędu ze stałymi współczynnikami*).

## Recursive definitions (*definicje rekurencyjne*)

We say that a sequence of terms (e.g. symbols, numbers, sets, structures, processes) is **defined recursively** (*zdefiniowany rekurencyjnie*) if:

> \(P) A certain finite set of terms of the sequence is specified, usually the first few terms or the first term.
>
> \(R) The remaining terms of the sequence are defined by means of the preceding terms.

A formula defining a sequence in this way is called a formula, a **recurrence equation** (*równanie rekurencyjne*) or a **recurrence relation** (*zależność rekurencyjna*). Condition (P) contains the beginning, or initial step (*krok początkowy*), of the definition. The remaining terms of the sequence are determined one after another by the rule (R).

The examples of recurrence relations given above satisfy these conditions, so they are recursive definitions of sequences of elements of an arbitrary set.

Not only sequences can be defined recursively, but also sets (that is, where the order of the elements does not matter, only the content of the set). In this case we have one initial condition, several recursive conditions (*warunki rekurencyjne*), and a closing condition (*warunek końcowy*).

**Example.** The set of all formulas (*For*) of **propositional calculus (KRZ)** is defined as follows:

| | |
|---|---|
| **P** | Propositional variables are formulas: $p, q, r, \ldots \in For$. |
| **R.1** | If $\alpha \in For$, then $\sim\alpha \in For$. |
| **R.2** | If $\alpha, \beta \in For$, then $(\alpha \to \beta) \in For$. |
| **R.3** | If $\alpha, \beta \in For$, then $(\alpha \vee \beta) \in For$. |
| **R.4** | If $\alpha, \beta \in For$, then $(\alpha \wedge \beta) \in For$. |
| **R.5** | If $\alpha, \beta \in For$, then $(\alpha \equiv \beta) \in For$. |
| **T** | Every formula of KRZ is built from propositional variables, connectives and brackets according to the rules given in points P and R.1 to R.5. |

The **closing condition T** is needed in the above definition because all the conditions in this definition are merely sufficient conditions (*warunki wystarczające*), so we have to add that nothing other than the formulas admitted by these conditions belongs to the set *For*. We could have formulated this definition differently, and then the closing condition would not be needed.

## Example: the Towers of Hanoi (*Wieże Hanoi*)

![[v2lec03_p04_hanoi-toy.svg|420]]

**The Towers of Hanoi** (*Wieże Hanoi*) is a problem that consists of rebuilding, while keeping its shape, a tower of disks (*krążki*) of different diameters (a popular puzzle). While moving the disks one may use a buffer (*bufor*), represented here by an additional peg (*słupek*), under the general rule that a disk with a larger diameter may never be placed on a smaller one, and several disks may not be moved at once. It is an example of a task whose *computational complexity* (*złożoność obliczeniowa*) grows extremely fast as the input parameter (*parametr wejściowy*), i.e. the number of elements of the tower, increases.

**The question is: how many moves are needed to move 64 disks?**

**History of the puzzle:** The Towers of Hanoi puzzle probably originated in East Asia in the 19th century or earlier. The disks were ceramic and were produced in China, Japan and Vietnam.

The game was first brought to the West by the French mathematician Édouard Lucas in 1883. The set that was sold came with a Tibetan legend, according to which monks in the temple of Brahma are solving this puzzle for 64 golden disks.

The legend says that when the monks finish the task, the world will end. Assuming that they make 1 move per second, building the tower will take $18\,446\,744\,073\,709\,551\,615$ seconds (nearly 18.5 quintillion), that is about 584.6 billion years!

### The recurrence relation

The recurrence equation determining the minimal number of moves $R_n$ needed to solve the Towers of Hanoi problem for $n$ disks:

$$
R_1 = 1
$$

$$
R_n = 2R_{n-1} + 1
$$

**Proof.** It is enough to notice that in order to move all $n$ disks we must first move $n-1$ disks to free the bottom disk, that is, make as many moves as were needed to move $n-1$ disks, i.e. $R_{n-1}$. Next we must move the bottom disk (1 move) and once again move the $n-1$ disks onto this largest disk, that is, again $R_{n-1}$ moves. (See the diagram.)

![[v2lec03_p05_hanoi-recursion.svg|440]]

**(!) "Recursive thinking":** It is enough to assume that the term (value) $a_{n-1}$ of the sequence is known, and only to express $a_n$ appropriately under this assumption. The **induction hypothesis** (*hipoteza indukcyjna*) in mathematical induction (*indukcja matematyczna*) works similarly.

Computing some sets may turn out to be difficult, or even quite tedious, with combinatorial methods (which we will meet soon), but very simple if the set can be defined recursively, after which a machine can do the work for us.

## Example: the rabbit counting problem, the origin of the Fibonacci sequence (*ciąg Fibonacciego*)

One cannot discuss recurrence relations without discussing the famous Fibonacci sequence and where it comes from.

Imagine a rabbit farm where we study the rate of growth of the population. The problem is to estimate how many pairs of rabbits we will have after a given time ($n$ months), under certain simplified conditions:

**At the start we have one pair of young rabbits.** Each pair of rabbits becomes fertile only one month after birth. That is, in the month of birth and in the first month of life a pair cannot reproduce. For simplicity we assume that **rabbits are born at the very beginning of a month**, so they reproduce for the first time only at the beginning of the second month after birth. Moreover, **each fertile pair gives birth to exactly one new pair of rabbits every month**. **Rabbits do not die**, so their number can only grow. We want to find a recurrence relation for the number $F_n$ of pairs of rabbits at the beginning of the $n$-th month.

Let us work out how many pairs of rabbits there should be in the first few months.

| | |
|---|---|
| $F_0 = 1$ | Just after birth the first pair is infertile, so the total of all pairs is only this one newborn pair. |
| $F_1 = 1$ | At the beginning of the first month after birth the first pair is still infertile, so the total of all pairs is still only this one infertile pair. |
| $F_2 = 2$ | At the beginning of the second month the first pair gives birth for the first time to one pair, which of course just after birth is still infertile. |

**So how many pairs of rabbits will there be at the beginning of the $n$-th month? Let us think recursively!**

In this model rabbits do not die, by assumption, so all the pairs that were already alive in the previous month will also be there in the next month. So at the beginning of the $n$-th month there will be at least $F_{n-1}$ pairs of rabbits. But that is not all. Every pair of rabbits that is at least two months old, that is $F_{n-2}$ pairs in total, will reproduce at the beginning of the $n$-th month. This justifies the relation

$$
F_n = F_{n-1} + F_{n-2}.
$$

*Alternatively, we can reason as follows.* Rabbits do not die, so at the beginning of the $n$-th month there will be at least $F_{n-1}$ pairs of rabbits (that is, as many as in the previous month). Now suppose that each of these pairs reproduces in the $n$-th month, which gives $F_n = 2F_{n-1}$ in total. But in this calculation we have also assumed that the $X$ pairs of rabbits born last month will already reproduce at the beginning of the $n$-th month, which is false, because they are one month too young. Since we have counted $X$ too many, $F_n$ should equal $2F_{n-1} - X$. And what is $X$? These are the pairs that did not yet exist two months ago and were born only at the beginning of the previous month. Hence there are $X = F_{n-1} - F_{n-2}$ of them. So at the beginning of the $n$-th month there are

$$
2F_{n-1} - (F_{n-1} - F_{n-2}) \text{ pairs.}
$$

And of course, $2F_{n-1} - (F_{n-1} - F_{n-2}) = F_{n-1} + F_{n-2}$.

**Exercise.** In how many ways $s_n$ can one climb a staircase of $n$ steps if at each step one can go up 1 or 2 stairs? Give a recursive formula (*wzór rekurencyjny*) for $s_n$.

*Hint:* think recursively!

**Exercise.** For a grid of $m \times n$ cells, give a recursive formula for the number of all paths from the extreme top-left cell A, i.e. $(1,1)$, to the extreme bottom-right cell B, i.e. $(m, n)$, for $m, n \geq 1$, if one may only move to the right or down.

![[v2lec03_p07_grid-paths.svg|340]]

*Hint:* think recursively, and it is worth considering two cases, where the first step from cell A is down or to the right.

## Example: ordering $2^n$ distinct integers by merging, **merge sort**

We will first solve the problem of so-called sorting by merging (*sortowanie przez łączenie*). We have $2^n$ distinct integers. Our task is to arrange all the numbers in order from the largest to the smallest. We will do it in the following way. First we split the set of numbers into two parts of $2^{n-1}$ numbers each.

Next, we order each of these parts in the same way, from the largest to the smallest. Then we compare the largest numbers of both parts and put the larger of them aside as the largest of all. Then we compare the largest numbers of both parts (one of these parts is now smaller, because one number has been removed from it). We put the larger number aside as the second one. And so on.

We still need to explain how we order the two parts. Well, we do it in the same way. We split each of these parts again into two parts, order them and merge them together. Each of these smaller parts is again ordered in the same way: we split it into two parts and then merge them together. And so on.

**Example.** Sorting the set $\{1,2,3,4,5,6,7,8\}$ with the **merge sort** algorithm.

![[v2lec03_p08_merge-sort.svg|620]]

Finally we reach parts containing only two numbers, and then a single comparison is enough to order such a small part. **How many comparisons** (*porównania*) **are needed to order all the numbers in a set of $2^n$ numbers with this method?** We are interested in the maximal number of comparisons: we do not assume that we will be lucky (example\*) with the original unordered arrangement of the numbers.

\***Example:** Suppose that the set $\{1,2,3,4,5,6,7,8\}$ is already partly ordered. We have two parts of 4 numbers each, where all are ordered within their part.

| | Ideal (lucky) arrangement | Intermediate arrangement | Worst arrangement |
|---|---|---|---|
| Part 1 | 1,2,3,4 | 1,2,3,8 | 1,3,5,7 |
| Part 2 | 5,6,7,8 | 4,5,6,7 | 2,4,6,8 |

*Analysis:* In the ideal ordering we make only 4 comparisons to order all 8 elements. In the worst case we must make $7 = 2 \cdot 4 - 1$ comparisons (that is, in our general case $2 \cdot 2^{n-1} - 1$ comparisons; the $-1$ is because the last remaining number no longer has to be compared, as we know it is the smallest). In the example of the intermediate case we make 5 comparisons.

$$
P_n = 2P_{n-1} + 2 \cdot 2^{n-1} - 1 = 2P_{n-1} + 2^n - 1
$$

## Example: **binary search**

We are looking for the 5th element of the list, i.e. the name *Emilia*.

![[v2lec03_p09_binary-search.svg|620]]

**Step 1:**

$$
\left\lfloor \frac{8}{2} \right\rfloor = 4 \ (\text{fourth element}) < 5,
$$

so we continue searching in the part 5 to 8 of the list, ignoring the part 1 to 4.

**Step 2:**

$$
\left\lfloor \frac{4}{2} \right\rfloor = 2 \ (\text{sixth element}) > 5,
$$

(translator's clarification: the 2nd element of the remaining part 5 to 8, i.e. the sixth element of the list), so we continue searching in the part 5 to 6 of the list, ignoring the part 7 to 8.

**Step 3:**

$$
\left\lfloor \frac{2}{2} \right\rfloor = 1 \ (\text{fifth element}) = 5.
$$

The end.

**Example.** Searching an ordered list (*uporządkowana lista*) of length $2^k$, $k \in \mathbb{N}$: **binary search**.

The recursive formula for the maximal number of comparisons:

$$
P_{2n} = P_n + 1 \qquad \text{or} \qquad P_n = P_{n/2} + 1
$$

Initial term (*wyraz początkowy*): in the case of a single element we make 0 comparisons.

$$
P_1 = 0
$$

## Example: words without two consecutive letters $a$

**Example.** Let $\Sigma = \{a, b, c\}$. We are interested in the number $s_n$ of words (*słowa*) of length $n$ in which two letters $a$ do not occur in a row, that is, words that do not contain the string (*ciąg znaków*) $aa$. We want to find a recurrence equation for $s_n$.

**Solution.** Let $B_n$ be the set of words in $\Sigma^n$ in which the string $aa$ does not occur, and let $s_n$ denote the number of words in $B_n$.

Then $B_0 = \{\lambda\}$, $B_1 = \{a, b, c\}$, $B_2 = \{bb, bc, cb, cc, ab, ba, ac, ca\}$. Hence $s_0 = 1$, $s_1 = 3$, $s_2 = 9 - 1 = 8$.

If a word in $\Sigma^n$ ends with $b$, it can be preceded by any word from $B_{n-1}$. Hence $s_{n-1}$ words in $B_n$ end with the letter $b$. Similarly, $s_{n-1}$ words in $B_n$ end with the letter $c$. Hence $2s_{n-1}$ words in $B_n$ end with the letter $b$ or $c$.

And how many words in $B_n$ end with the letter $a$? If a word in $B_n$ ends with the letter $a$, that letter must be preceded by a word from $\Sigma^{n-1}$ that does not end with the letter $a$. That is, it must be preceded by a word from $B_{n-1}$ that ends with $b$ or $c$. How many such words are there? They are all the words from $B_{n-2}$ with the letter $b$ or $c$ added in position $n-1$. So there are $2s_{n-2}$ of them:

$$
s_n = 2s_{n-1} + 2s_{n-2}
$$

*Alternatively, we can reason as follows.* Suppose that there are $3s_{n-1}$ words satisfying the condition, that is, any word from $B_{n-1}$ followed by the letter $a$ or $b$ or $c$. But in this count we have also included the words from $B_{n-1}$ that end with the letter $a$ (followed by another $a$), which is not allowed: we do not want to count these strings. And how many of them are there? The reasoning is similar to the previous version: there are as many words in $B_{n-1}$ ending with $a$ as there are words in $B_{n-2}$ not ending with $a$, i.e. ending with $b$ or $c$, that is, as many as words from $B_{n-3}$ with the letter $b$ or $c$ added in position $n-2$, which gives $2s_{n-3}$ in total. So it follows that

$$
s_n = 3s_{n-1} - 2s_{n-3}
$$

We can check that the first few terms of the sequence $s_n$ agree for both versions, but to be certain we would have to solve the recurrences, finding the explicit formula, and make sure that it is the same for both formulas. Here are the first few terms:

| First formula | Second formula |
|---|---|
| $s_3 = 2(3 + 8) = 22$ | $s_3 = 3 \cdot 8 - 2 \cdot 1 = 22$ |
| $s_4 = 2(8 + 22) = 60$ | $s_4 = 3 \cdot 22 - 2 \cdot 3 = 60$ |
| $s_5 = 2(60 + 22) = 164$ | $s_5 = 3 \cdot 60 - 2 \cdot 8 = 164$ |
| $s_6 = 2(164 + 60) = 448$ | $s_6 = 3 \cdot 164 - 2 \cdot 22 = 448$ |

## A harder example (or maybe not so hard after all?)

**Example 6.** Find a recurrence equation for the number $t_n$ of words of length $n$ over the three-letter alphabet (*trzyliterowy alfabet*) $\Sigma = \{a, b, c\}$ containing an even number of symbols $a$.

**Solution.** Let $B_n$ be the set of words in $\Sigma^n$ in which an even number of symbols $a$ occurs, and let $t_n$ denote the number of words in $B_n$.

Then $B_0 = \{\lambda\}$, $B_1 = \{b, c\}$, $B_2 = \{aa, bb, bc, cb, cc\}$. Hence $t_0 = 1$, $t_1 = 2$, $t_2 = 5$. We count the words in $B_n$ by looking at the last letter.

If a word in $\Sigma^n$ ends with $b$, it can be preceded by any word from $B_{n-1}$. Hence $t_{n-1}$ words in $B_n$ end with the letter $b$. Similarly, $t_{n-1}$ words in $B_n$ end with the letter $c$. Hence $2t_{n-1}$ words in $B_n$ end with the symbol $b$ or $c$.

If a word in $B_n$ ends with the letter $a$, that letter must be preceded by a word from $\Sigma^{n-1}$ containing an odd number of letters $a$. Since $\Sigma^{n-1}$ has $3^{n-1}$ words, $3^{n-1} - t_{n-1}$ of them must have an odd number of letters $a$. Hence $3^{n-1} - t_{n-1}$ words in $B_n$ end with the letter $a$.

Therefore,

$$
t_n = 2t_{n-1} + (3^{n-1} - t_{n-1}) = 3^{n-1} + t_{n-1}
$$

for $n \geq 1$.

Hence

$$
t_3 = 3^2 + t_2 = 9 + 5 = 14,
$$

$$
t_4 = 3^3 + t_3 = 27 + 14 = 41, \quad \text{etc.}
$$

(Ross, Wright, p. 232.)

## Explicit form, explicit formula, and THE ITERATION METHOD (*forma jawna, wzór jawny i metoda iteracyjna*)

In the theory of recurrences an important issue is solving a recurrence relation in ***explicit form*** (*jawna forma*), that is, obtaining an expression in which the sought value $R(n)$ depends only on $n$. One of the methods of determining the explicit form is called ***the iteration method*** (*metoda iteracyjna*).

**Example (explicit form of a recurrence relation).**

Arithmetic and geometric sequences (*ciągi arytmetyczne i geometryczne*).

A numerical sequence (*ciąg liczbowy*) $(a_n)$ is called an **arithmetic sequence** (*ciąg arytmetyczny*) if for some number $r$, called the common difference (*różnica ciągu*) of the sequence, we have ($\forall n \geq 1$):

| | |
|---|---|
| **Recurrence relation:** | $a_{n+1} = a_n + r$ |
| **Explicit form:** | $a_{n+1} = a_1 + nr$ |

A numerical sequence $(a_n)$ is called a **geometric sequence** (*ciąg geometryczny*) if there is a constant $q$, called the common ratio (*iloraz ciągu*) of the sequence, for which the following formula holds ($\forall n \geq 1$):

| | |
|---|---|
| **Recurrence relation:** | $a_{n+1} = q a_n$ |
| **Explicit form:** | $a_{n+1} = q^n a_1$ |

### Finding the explicit form of a recurrence equation by the iteration method

Solving the recurrence for the Towers of Hanoi, that is, finding the explicit formula for $R_n$ by the iteration method, goes as follows:

$$
R_n = 2R_{n-1} + 1
$$

$$
\begin{aligned}
R_1 &= 1 \\
R_2 &= 2 \cdot 1 + 1 &&= 2^1 + 1 \\
R_3 &= 2 \cdot (2 + 1) + 1 &&= 2^2 + 2 + 1 \\
R_4 &= 2 \cdot (2^2 + 2 + 1) + 1 &&= 2^3 + 2^2 + 2 + 1 \\
R_5 &= 2 \cdot (2^3 + 2^2 + 2 + 1) + 1 &&= 2^4 + 2^3 + 2^2 + 2 + 1 \\
R_6 &= 2 \cdot (2^4 + 2^3 + 2^2 + 2 + 1) + 1 &&= 2^5 + 2^4 + 2^3 + 2^2 + 2 + 1
\end{aligned}
$$

So it looks like

$$
R_n = 2^{n-1} + 2^{n-2} + \dots + 2^2 + 2 + 1.
$$

Now, applying the theorem on the *geometric series* (*szereg geometryczny*)

$$
\sum_{k=0}^{n-1} ar^k = S_n = a + ar + ar^2 + ar^3 + \dots + ar^{n-1} = \frac{a(1 - r^n)}{1 - r}
$$

> *Translator's note:* the original writes the upper limit of the sum as $n$; with the terms listed (ending at $ar^{n-1}$) and the closed form $\frac{a(1-r^n)}{1-r}$, the upper limit is $n-1$.

we obtain the following formula, where $a = 1$, $r = 2$:

$$
2^{n-1} + 2^{n-2} + \dots + 2^2 + 2 + 1 = 1 \cdot \frac{1 - 2^n}{1 - 2} = 2^n - 1.
$$

We should check that the formula is correct, to be sure. We will prove it by mathematical induction.

**Hypothesis** (*hipoteza*): $R_n = 2R_{n-1} + 1 = 2^n - 1$

**Proof (by induction).**

$$
R_1 = 2^1 - 1 = 1
$$

Now suppose that the statement is true for $n - 1$; we have to prove from this that it is also true for $n$. We start from the recursive formula:

$$
R_n = 2R_{n-1} + 1
$$

We substitute $2^{n-1} - 1$ in place of $R_{n-1}$, according to the induction assumption (*założenie indukcyjne*):

$$
\begin{aligned}
R_n &= 2(2^{n-1} - 1) + 1 \\
R_n &= 2 \cdot 2^{n-1} - 2 + 1 \\
R_n &= 2^n - 1
\end{aligned}
$$

## The "divide and conquer" paradigm of algorithms and the substitution method (*metoda przez podstawianie*)

**Divide and conquer** (*dziel i zwyciężaj*) is one of the main methods of designing algorithms in computer science, leading to very efficient solutions. The name comes from the Latin maxim divide and rule (Latin *divide et impera*). In this strategy the problem is divided recursively into two or more smaller subproblems (*podproblemy*) of the same (or a similar) type, until the pieces become simple enough to be solved directly. Then the solutions obtained for the subproblems are combined, giving the solution of the whole task. We have already discussed two examples of algorithms of this type in a preliminary way: *binary search* and *merge sort*.

The general recursive scheme (*ogólny schemat rekurencyjny*) of divide and conquer algorithms has the following form:

$$
P_n = aP_{n/b} + f(n),
$$

where $a, b \in \mathbb{N}$ are parameters concerning the number of divisions and the specifics of the algorithm, and $f(n)$ is a function of the parameter $n$, or a free term (e.g. a constant), also depending on the specifics of the algorithm. Most often in practice, when the problem is successively divided into two subproblems, the form is as follows:

$$
P_n = aP_{n/2} + f(n).
$$

**Example.** The recurrence for the number of comparisons in the *binary search* algorithm has the following parameters: $a = 1$, $b = 2$, and $f(n) = 1$. That is:

$$
P_n = P_{n/2} + 1, \qquad P_1 = 0.
$$

**Example.** The recurrence for the number of comparisons in the *merge sort* algorithm has the following parameters: $a = 2$, $b = 2$, and $f(n) = n - 1$, because one should note that we obtain the special case $P_n = 2P_{n-1} + 2^n - 1$ if we take $n = 2^k$ for some $k \in \mathbb{N}$ in the following formula:

$$
P_n = 2P_{n/2} + n - 1.
$$

**Example.** Solving the recurrence for the number of comparisons in the *binary search* algorithm by **the substitution method**.

$$
\begin{aligned}
P_n &= P_{n/2} + 1 && \qquad P_{n/2} = P_{n/4} + 1 \\
&= \left(P_{n/2^2} + 1\right) + 1 && \qquad P_{n/2^2} = P_{n/2^3} + 1 \\
&= \left(\left(P_{n/2^3} + 1\right) + 1\right) + 1 && \qquad P_{n/2^3} = P_{n/2^4} + 1 \\
&= \left(\left(\left(P_{n/2^4} + 1\right) + 1\right) + 1\right) + 1 \\
&\ \ \vdots \\
&= P_{n/2^k} + k \\
&= P_1 + k
\end{aligned}
$$

For what value of $k$ does $P_{n/2^k} = P_1$ hold? If $\frac{n}{2^k} = 1$, then $n = 2^k$, that is, $k = \log n$.

So $P_n = P_1 + k = \log n$.

**Exercise.** Solve the *merge sort* recurrence by the substitution method.

## Linear homogeneous recurrence equations with constant coefficients (*równania liniowe jednorodne rekurencyjne o stałych współczynnikach*)

**Definition:** A *linear homogeneous recurrence equation of order $p$ with constant coefficients* (*liniowe, jednorodne równanie rekurencyjne rzędu $p$ o stałych współczynnikach*) is an equation of the form

$$
(1) \qquad x_n = c_1 x_{n-1} + c_2 x_{n-2} + \dots + c_p x_{n-p}
$$

for some constants $c_1, c_2, \dots, c_p \in \mathbb{R} \setminus \{0\}$. The *initial (boundary) condition* of equation (1) is the set of equalities that fix the first $p$ terms of the sequence, $x_0, x_1, \dots, x_{p-1}$. A *solution of the recurrence equation* (*rozwiązanie równania rekurencyjnego*) (1) is any numerical sequence $(r_n)_{n \geq 0}$ that satisfies (1).

The following discussion, and the theorems and methodology it contains, apply to equations of any order, but for simplicity we will focus on linear homogeneous recurrence equations with constant coefficients *of the second order*.

> **Definition:** A second-order linear homogeneous recurrence equation with constant coefficients is a recurrence equation of the form
>
> $$
> a_n = Aa_{n-1} + Ba_{n-2},
> $$
>
> where $A, B \in \mathbb{R}$ and $B \neq 0$.

Let us begin this section with a preliminary discussion, which mainly motivates the theorem. Consider a second-order linear homogeneous recurrence equation with constant coefficients:

$$
(2) \qquad a_n = Aa_{n-1} + Ba_{n-2}
$$

Relation (2) is satisfied when all $a_i = 0$, but it also has non-zero solutions. Suppose that for some number $t$ with $t \neq 0$ the sequence

$$
1, t, t^2, t^3, \dots, t^n, \dots
$$

satisfies relation (2). This means that every term of the sequence equals $A$ times the previous term plus $B$ times the term two places before. So for all integers $n \geq 2$,

$$
t^n = At^{n-1} + Bt^{n-2}.
$$

Dividing by $t^{n-2}$ we get

$$
t^2 = At + B
$$

or, equivalently,

$$
t^2 - At - B = 0.
$$

This is a quadratic equation (*równanie kwadratowe*), and the values of $t$ are the roots (*pierwiastki*) that satisfy it. We also call it the **characteristic equation** (*równanie charakterystyczne*) of the recurrence relation (2).

A few more formal steps are needed to justify the following theorem, but their details are not crucial for us. For those interested, I recommend reading the following material: Susanna Epp (section 5.8), Ross & Wright (section 4.4).

### Case 1: Two roots (*dwa pierwiastki*)

> **Theorem:** Suppose that the sequence $a_0, a_1, a_2, \dots$ satisfies the recurrence relation
>
> $$
> a_n = Aa_{n-1} + Ba_{n-2}.
> $$
>
> If the characteristic equation $x^2 - Ax - B = 0$ has **two distinct roots** $r_1, r_2 \in \mathbb{R}$, then the sequence $a_0, a_1, a_2, \dots$ has an explicit formula of the form
>
> $$
> a_n = c_1 r_1^n + c_2 r_2^n,
> $$
>
> where $c_1, c_2$ are arbitrary constants whose values can be determined from the initial conditions $a_0$ and $a_1$.

### Case 2: One root (*jeden pierwiastek*)

> **Theorem:** Suppose that the sequence $a_0, a_1, a_2, \dots$ satisfies the recurrence relation
>
> $$
> a_n = Aa_{n-1} + Ba_{n-2}.
> $$
>
> If the characteristic equation $x^2 - Ax - B = 0$ has **one root** $r \in \mathbb{R}$, then the sequence $a_0, a_1, a_2, \dots$ has an explicit formula of the form
>
> $$
> a_n = c_1 r^n + c_2 n r^n,
> $$
>
> where $c_1, c_2$ are arbitrary constants whose values can be determined from the initial conditions $a_0$ and $a_1$.

### Examples

**Example (2 distinct roots):** Consider the recurrence relation $s_n = s_{n-1} + 2s_{n-2}$ with the initial conditions $s_0 = s_1 = 3$. So $A = 1$, $B = 2$.

The characteristic equation $x^2 - x - 2 = 0$ has the solutions $r_1 = 2$, $r_2 = -1$, because $x^2 - x - 2 = (x - 2)(x + 1)$. So the case of the theorem concerning two solutions applies. That is, the general solution (*rozwiązanie ogólne*) has the form

$$
s_n = c_1 2^n + c_2 (-1)^n
$$

for some constants $c_1, c_2 \in \mathbb{R}$ and for $n \in \mathbb{N}$. Substituting $n = 0$ and $n = 1$ we get

$$
s_0 = c_1 2^0 + c_2 (-1)^0 = c_1 + c_2 = 3
$$

and

$$
s_1 = c_1 2^1 + c_2 (-1)^1 = 2c_1 - c_2 = 3.
$$

So $c_2 = 3 - c_1$, from the first equation. Substituting $c_2$ into the second equation we get $2c_1 - (3 - c_1) = 3$, so $3c_1 = 6$, that is, $c_1 = 2$. Hence $c_2 = 1$. So finally we have

$$
s_n = 2 \cdot 2^n + 1 \cdot (-1)^n = 2^{n+1} + (-1)^n
$$

for $n \in \mathbb{N}$.

**Example (one root):** Consider the sequence $(s_n)_{n \in \mathbb{N}}$ defined by the formulas, for $n \geq 2$:

$$
s_0 = 1, \quad s_1 = -3, \quad s_n = 6s_{n-1} - 9s_{n-2}.
$$

The characteristic equation is $x^2 - 6x + 9 = 0$, which has one solution, namely $r = 3$, because $x^2 - 6x + 9 = (x - 3)^2$, so the general solution of the recurrence has the form

$$
s_n = c_1 3^n + c_2 n 3^n
$$

for some constants $c_1, c_2 \in \mathbb{R}$ and $n \in \mathbb{N}$.

Substituting $n = 0$ and $n = 1$ we get

$$
s_0 = c_1 3^0 + c_2 \cdot 0 \cdot 3^0 = c_1 = 1
$$

and

$$
s_1 = c_1 3^1 + c_2 \cdot 1 \cdot 3^1 = 3c_1 + 3c_2 = -3.
$$

So $3c_2 = -6$, hence $c_2 = -2$. Therefore

$$
s_n = 3^n - 2n3^n \quad \text{for } n \in \mathbb{N}.
$$

**Example:** Consider the Fibonacci sequence: $1, 1, 2, 3, 5, 8, 13, \dots$

We know that it satisfies the following recurrence relation:

$$
F_0 = 1, \quad F_1 = 1, \quad F_n = F_{n-1} + F_{n-2}.
$$

**The characteristic equation of this recurrence has the form** $x^2 - x - 1 = 0$. We solve it with the formula

$$
x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}
$$

for $ax^2 + bx + c = 0$.

> *Translator's note:* the original prints the numerator as $b \pm \sqrt{b^2 - 4ac}$ (missing the minus sign); the computation that follows uses the correct $-b$.

So in our case:

$$
x = \frac{-(-1) \pm \sqrt{(-1)^2 - 4 \cdot 1 \cdot (-1)}}{2 \cdot 1} = \frac{1 \pm \sqrt{5}}{2}.
$$

So we have two roots:

$$
r_1 = \frac{1 + \sqrt{5}}{2}, \qquad r_2 = \frac{1 - \sqrt{5}}{2}.
$$

That is, the general solution has the following form:

$$
F_n = c_1 r_1^n + c_2 r_2^n = c_1 \left(\frac{1 + \sqrt{5}}{2}\right)^n + c_2 \left(\frac{1 - \sqrt{5}}{2}\right)^n
$$

for $n \in \mathbb{N}$.

Nota bene, $r_1$ is the so-called *golden number* (*złota liczba*), arising from the *golden ratio* (*złoty podział*).

When determining $c_1$ and $c_2$ it will be more convenient to keep the notation $r_1$ and $r_2$. Substituting $n = 0$ and $n = 1$, together with the fact that $F_0 = F_1 = 1$, we get

$$
c_1 + c_2 = 1 \quad \text{and} \quad c_1 r_1 + c_2 r_2 = 1.
$$

If we substitute $c_2 = 1 - c_1$ into the second equation, we get $c_1 r_1 + (1 - c_1) r_2 = 1$, so $c_1 r_1 + r_2 - c_1 r_2 = 1$, that is, $c_1(r_1 - r_2) = 1 - r_2$, and

$$
c_1 = \frac{1 - r_2}{r_1 - r_2}.
$$

Since $r_1 + r_2 = 1$ and $r_1 - r_2 = \sqrt{5}$, it follows that $c_1 = \frac{r_1}{\sqrt{5}}$. Next $c_2 = 1 - c_1$, that is,

$$
c_2 = \frac{\sqrt{5} - r_1}{\sqrt{5}} = \frac{-r_2}{\sqrt{5}}.
$$

Finally

$$
F_n = c_1 r_1^n + c_2 r_2^n = \frac{r_1}{\sqrt{5}} r_1^n - \frac{r_2}{\sqrt{5}} r_2^n = \frac{1}{\sqrt{5}}\left(r_1^{n+1} - r_2^{n+1}\right).
$$

> *Translator's note:* in the original the last expression is printed with a plus sign, $\frac{1}{\sqrt{5}}(r_1^{n+1} + r_2^{n+1})$; it must be a minus, as the previous step and the final formula below show.

So

$$
F_n = \frac{1}{\sqrt{5}}\left(\left(\frac{1 + \sqrt{5}}{2}\right)^{n+1} - \left(\frac{1 - \sqrt{5}}{2}\right)^{n+1}\right).
$$
