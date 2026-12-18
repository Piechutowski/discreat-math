# Discrete Mathematics (dr Popieluch): Elements of Combinatorics (*Elementy kombinatoryki*)

> Translated from `pdf_pl/03__combinatorics.pdf`.
> Polish terms are given in italics in parentheses, e.g. **permutation** (*permutacja*), so you can match them with the original.
> Every page carries the header *"(WSB) DISCRETE MATHEMATICS: Elements of Combinatorics. Mariusz Popieluch"*.
> The last page of the original already contains a passage in English (the "LHS / RHS" argument at the end); it is kept as written.

**Discrete Mathematics**\
**Elements of Combinatorics**\
Lecture: dr Mariusz Popieluch

## Table of contents

**Part I**

- The product rule (*zasada iloczynu*)
- Permutations with and without repetition (*permutacje z powtórzeniami i bez powtórzeń*), the factorial function (*funkcja silni*)
- Counting non-equivalent permutations (*nierównoważne permutacje*)
- Combinations (*kombinacje*), the Newton symbol (*symbol Newtona*), i.e. the binomial coefficient
- The inclusion-exclusion principle (*zasada włączeń i wyłączeń*)
- Counting a set by counting its complement (*dopełnienie*)

**Part II**

- Combinations with repetition (*kombinacje z powtórzeniami*)
- Partitions of a set (*podziały zbioru*)
- The Dirichlet pigeonhole principle (*zasada szufladkowa Dirichleta*)

## The product rule (*prawo iloczynu*)

> **The product rule** (*prawo iloczynu*). If a given operation consists of $k$ steps such that:
>
> - the 1st step can be performed in $n_1$ ways,
> - the 2nd step can be performed in $n_2$ ways [regardless of how the 1st step was performed],
> - $\vdots$
> - step $k$ can be performed in $n_k$ ways [regardless of how the previous steps were performed],
>
> then the whole operation can be performed in $n_1 \cdot n_2 \cdot \ldots \cdot n_k$ ways.

**Example.** How many possible outcomes are there when a coin is tossed three times in a row?

$$
2 \cdot 2 \cdot 2 = 2^3
$$

![[v2lec04b_p01_three-coin-tosses-tree.svg|520]]

In how many ways can one toss a coin once and then roll a die once?

$$
2 \cdot 6
$$

![[v2lec04b_p01_coin-then-die-tree.svg|400]]

**Example.** How many ways are there to draw (with replacement) 7 cards from a deck of 52 cards? $52^7$

**Example.** How many 10-symbol passwords consisting only of digits are there? $10^{10}$

**Example.** In how many ways can one toss a coin 5 times, then roll a die 10 times, and then draw a random card from a deck of 52 cards? $2^5 \cdot 6^{10} \cdot 52$

## Permutations of $n$ elements (*permutacje n elementów*)

**Definition.** An **ordinary permutation** (*permutacja zwykła*), briefly a **permutation** (*permutacja*), of $n$ elements is any ordering (*uporządkowanie*) of them.

**Example 2.1**

How many ways are there to arrange 10 people in a row of 10 chairs?

Such an arrangement is called a permutation.

We can imagine solving this problem as a 10-step process:

- **Step 1**: we choose a person for the first chair.
- **Step 2**: we choose a person for the second chair.
- $\vdots$
- **Step 10**: we choose a person for the tenth chair.

Strictly speaking, the product rule does not apply here *directly*, but the idea is the same, with the essential difference that **the pool of objects (symbols) changes (shrinks) at every step**.

1. Any of the people can be chosen for the first chair, so there are 10 ways to choose the person for the first chair.
2. Any of the people can be chosen for the second chair except the one chosen for the first chair, so there are 9 ways to choose the person for the second chair.

   **...** In general, the number of ways of choosing a person at each step is one less than at the previous step.

10. When choosing the person for the tenth chair, only one person remains: the one who was not chosen for any of the other nine chairs.

So, by the *product rule*, there are $10 \cdot 9 \cdot \ldots \cdot 1 = 10! = 3\,628\,800$ ways to arrange 10 people in a row of 10 chairs.

More generally, for $n$ objects there are $n!$ permutations.

> **Theorem.** The number of all permutations of $n$ elements is given by the formula
>
> $$P(n) = n!$$

**Proof** (by induction): (exercise)

For $n = 1$ we have $P(1) = 1! = 1$. We assume that $P(k) = k!$ and compute $P(k+1)$. We form the $(k+1)$-element permutations from the $k$-element permutations by inserting the new, $(k+1)$-th element at the various positions of a $k$-element permutation. This element can be placed in exactly $k + 1$ positions (at the beginning, at the end, and between the elements).

So every $k$-element permutation gives rise to $k + 1$ new $(k+1)$-element permutations. And since there are $k!$ such $k$-element permutations, we get $P(k+1) = (k+1)\,k! = (k+1)!$, which proves the formula for every $n$. $\square$

### The functional view of permutations (*funkcyjna koncepcja permutacji*)

We can also think of a permutation of the elements of a set $S$ as a function, a **bijection** (*bijekcja*), $\sigma : S \longrightarrow S$.

**Example 2.2**

(a) How many ways are there to arrange the letters of the word KOMPUTER in a row?

$$
8!
$$

(b) How many ways are there to arrange the letters of the word KOMPUTER in a row if the letters K and O must stay next to each other in the correct order?

Note that in this situation we can treat "KO" as a single element, so effectively we have only 7 symbols: **[KO]** M P U T E R.

$$
7!
$$

(c) If the letters of the word KOMPUTER are arranged at random, what is the probability that the letters K and O will be next to each other in the correct order?

$$
\frac{7!}{8!} = \frac{7!}{8 \cdot 7!} = \frac{1}{8}
$$

## $k$-element variations of $n$ elements, without repetition (*wariacje bez powtórzeń*)

In §2 we gave a first discussion of permutations. Now we generalise this notion. It is fundamental for understanding the key notion of combinatorics, the combination, which we discuss in the next part of the lecture.

**Definition.** Every permutation of $k \le n$ distinct elements chosen from a set of $n$ distinct elements is called a **variation without repetition** (*wariacja bez powtórzeń*), briefly a **variation** (*wariacja*), of $n$ elements taken $k$ at a time, and we write $V(n, k)$.

(\*) Some textbooks use the notation $P(n, k)$.

**Example 4.1**

From the set $\{a, b, c\}$ the following 2-element variations can be formed:

$$
ab,\ ac,\ ba,\ bc,\ ca,\ cb.
$$

**Example 4.2** How many ways are there to arrange 10 people in a row of 4 chairs? The process is the same as in Example 2.1, except that there are fewer chairs than people.

1. Any of the people can be chosen for the first chair, so there are 10 ways to choose the person for the first chair.
2. Any of the people can be chosen for the second chair except the one chosen for the first chair, so there are 9 ways to choose the person for the second chair.
3. Any of the people can be chosen for the third chair except those chosen for the first and second chairs, so there are 8 ways to choose the person for the third chair.
4. When choosing the person for the fourth chair, there remain 7 people to choose from (i.e. $10 - 4 + 1$), so there are 7 ways to fill the fourth chair.

In general, there are $n(n-1)(n-2)\ldots(n-k+1)$ ways to arrange $k$ elements chosen from an $n$-element set (where $1 \le k \le n$). But this method is impractical in many cases. For example, in how many ways can 20 people be seated on 17 chairs? The answer is $20 \cdot 19 \cdot 18 \cdot 17 \cdot 16 \cdot 15 \cdot \ldots \cdot 5 \cdot 4 \cdot 3$. We can find a formula that makes the computation much easier.

Note that:

$$
\frac{n!}{(n-k)!} = \frac{n(n-1)(n-2)\ldots(n-k+1)\,(n-k)!}{(n-k)!}
$$

So:

$$
V(n, k) = \frac{n!}{(n-k)!}
$$

Note that when $n = k$ we have $V(n, k) = P(n)$.

**Example 4.3**

How many 4-element variations (**without repetition**) can be formed from a 10-element set?

$$
V(10, 4) = \frac{10!}{(10-4)!} = \frac{10 \cdot 9 \cdot 8 \cdot 7 \cdot 6!}{6!} = 5040
$$

### $k$-element variations of $n$ elements with repetition (*wariacje z powtórzeniami*)

(i.e. the pool of elements does not shrink):

$$
V(n, k) = n^k
$$

**Example 4.4**

How many 4-element variations (**with repetition**) can be formed from a 10-element set? $10^4$

## Permutations of non-equivalent elements (*permutacje nierównoważnych elementów*)

Sometimes we do not want to count all permutations, because we regard certain kinds of them as equivalent.

**Definition:** two permutations are called **equivalent** (*równoważne*) if they differ only in the arrangement of elements belonging to the same subset.

**Example.** Consider the set of four natural numbers $\{1, 2, 3, 4\}$. We split this set into two subsets: the subset of odd numbers $\{1, 3\}$ and the subset of even numbers $\{2, 4\}$.

The permutations

$$
1324 \quad \text{and} \quad 3142
$$

**are equivalent**, because the even and the odd numbers sit in the same positions (odd, odd, even, even), even though they are different numbers.

On the other hand, the permutations

$$
1324 \quad \text{and} \quad 1234
$$

**are not equivalent**.

**Example 3.1** We want to count the **distinct** permutations of the word ALA. All the permutations are (the underlined A is the "first" A):

| | | |
|:-:|:-:|:-:|
| <u>A</u>AL | <u>A</u>LA | L<u>A</u>A |
| A<u>A</u>L | AL<u>A</u> | LA<u>A</u> |

$P(n) = 3! = 6$, but there are only $3 = 3!/2!$ permutations that actually differ.

**Example 3.2** We want to count the **distinct** permutations of the word 0001. We can see that there should be 4 of them, but if we distinguished the zeros, all the permutations would look as follows (in the original the three zeros are told apart by colour; here they are written $0_a, 0_b, 0_c$):

| | | | |
|:-:|:-:|:-:|:-:|
| $0_a0_b0_c1$ | $0_a0_b10_c$ | $0_a10_b0_c$ | $10_a0_b0_c$ |
| $0_a0_c0_b1$ | $0_a0_c10_b$ | $0_a10_c0_b$ | $10_a0_c0_b$ |
| $0_b0_a0_c1$ | $0_b0_a10_c$ | $0_b10_a0_c$ | $10_b0_a0_c$ |
| $0_b0_c0_a1$ | $0_b0_c10_a$ | $0_b10_c0_a$ | $10_b0_c0_a$ |
| $0_c0_a0_b1$ | $0_c0_a10_b$ | $0_c10_a0_b$ | $10_c0_a0_b$ |
| $0_c0_b0_a1$ | $0_c0_b10_a$ | $0_c10_b0_a$ | $10_c0_b0_a$ |

$P(n) = 4! = 24$, but there are only $4 = 4!/3!$ permutations that differ.

We do not want to count "identical" permutations several times. More generally, we do not want to count several times permutations that are considered **equivalent**.

We formalise this idea as follows.

Suppose that a set consisting of $n$ distinct elements is split into $m$ disjoint subsets (*rozłączne podzbiory*). Denote by $n_i \ge 0$, for $i = 1, 2, \ldots, m$, the number of elements in each subset (the cardinality of the $i$-th subset). Of course $n_1 + n_2 + \ldots + n_m = n$.

**Example 3.3**

In Examples 3.1 and 3.2 each column is a set of equivalent permutations.

**Definition.** The set of all mutually equivalent permutations is called a **permutation with repetition** (*permutacja z powtórzeniami*).

**Example 3.6**

In Examples 3.1 and 3.2 we counted the permutations with repetition of the words ALA and 0001.

> **Theorem.** The number of all permutations that are mutually **non-equivalent** is equal to
>
> $$P(n, m) = \frac{n!}{n_1!\,n_2!\ldots n_m!}$$

**Comment:** in an algebraic context this formula is also known for giving the multinomial coefficients (*współczynniki wielomianowe*). We will return to this application when we discuss the Newton symbol $\binom{n}{k}$, which gives the values of the binomial coefficients.

**Proof:** From every permutation of $n$ elements one can obtain $n_1!$ equivalent permutations by rearranging the elements of the first subset. From the same permutation one can obtain $n_2!$ equivalent permutations by rearranging the elements of the second subset, and so on. So, by the product rule, from every permutation of $n$ elements one can obtain $n_1! \cdot n_2! \cdot \ldots \cdot n_m!$ permutations equivalent to it. Therefore:

$$
n_1! \cdot n_2! \cdot \ldots \cdot n_m! \cdot P(n, m) = n!
$$

from which the claim follows. $\square$

**Example 3.7**

How many distinct permutations of the word ABRAKADABRA are there?

$$
\frac{11!}{5!\,2!\,2!}
$$

**Example 3.8**

How many distinct permutations of the word MISSISIPI are there?

**Example 3.9**

How many distinct permutations of a binary string of length $n$ containing $k$ ones are there?

Analogously, this is the formula for a multinomial coefficient. We will look at this connection in the next lecture. We will also explore other applications of this formula, among others for counting partitions of sets.

## Counting a set by counting its complement (*dopełnienie*)

If $U$ is any non-empty set, the **universal set** (*zbiór uniwersalny*), $A \subseteq U$, and $|X|$ denotes the **cardinality** (*moc*) of a set $X$, then the following relation holds:

$$
|A| = |U| - |A^c|
$$

**Example:** How many positive 4-digit integers contain at least one 2 or 3?

Strategy: we want to compute $|L_2 \cup L_3|$, where $L_2$ and $L_3$ are, respectively, the sets of numbers in which at least one 2 occurs and in which at least one 3 occurs. It is easier to count all positive 4-digit numbers containing neither a 2 nor a 3, i.e. $|(L_2 \cup L_3)^c|$, and subtract that from the number of all positive four-digit numbers, i.e. $9 \cdot 10^3$.

$$
9 \cdot 10^3 - |(L_2 \cup L_3)^c| = 9000 - 7 \cdot 8^3 = 9000 - 3584 = 5416
$$

**Example:** In how many ways can the letters of the word "WARSZAWA" be arranged so that the letters W are not next to each other?

Strategy: it is easier to count the non-equivalent permutations in which the letters W are next to each other and subtract that from all non-equivalent permutations. That is:

$$
\frac{8!}{2!\,3!} - \frac{7!}{3!} = 3360 - 840 = 2520
$$

**Example:** How many 16-bit binary strings contain at most 13 ones?

**Strategy 1:** We use the formula for non-equivalent permutations for a string of length 16 made of the two symbols 0 and 1, and count all strings containing 0 ones, containing 1 one, 2 ones, and so on up to the strings containing 13 ones. Call this set $A$; its cardinality is:

$$
|A| = 1 + 16 + \frac{16!}{2!\,14!} + \frac{16!}{3!\,13!} + \frac{16!}{4!\,12!} + \ldots + \frac{16!}{12!\,4!} + \frac{16!}{13!\,3!}
$$

But this is, of course, unnecessarily laborious.

**Strategy 2:** In this case it is much easier to subtract from the number of all 16-bit strings (the universal set $U$ in this case) the number of strings containing 14 or 15 or 16 ones (i.e. the complement of $A$ in $U$):

$$
2^{16} - \left[\frac{16!}{14!\,2!} + 16 + 1\right] = |\wp(A)| - |A^c| = |A|
$$

> *Translator's note:* in the last equality the teacher writes $|\wp(A)|$; what is meant is $|U| = 2^{16}$, the number of all 16-bit strings.

## The inclusion-exclusion principle (*zasada włączeń i wyłączeń*)

The **inclusion-exclusion principle** (*zasada włączeń i wyłączeń*) in combinatorics is a technique used to count the elements of a set that satisfy certain conditions.

It consists of two steps:

1. Inclusion (*włączenie*): adding up the numbers of elements satisfying at least one of the conditions.
2. Exclusion (*wyłączenie*): subtracting the numbers of elements satisfying more than one condition, to avoid counting them twice.

The inclusion-exclusion principle allows precise counting of the elements satisfying given conditions, avoiding over-counting or omitting elements in combinatorial counting problems.

The formula for two sets:

$$
|A \cup B| = |A| + |B| - |A \cap B|
$$

**Example:** At a certain university there are 700 students in economics and 1200 in computer science. Among these students, 250 study economics and computer science at the same time. How many students in total study economics or computer science?

- $E$: the set of students studying economics
- $I$: the set of students studying computer science

So:

$$
|E \cup I| = |E| + |I| - |E \cap I| = 700 + 1200 - 250 = 1650
$$

**Example.** How many natural numbers in the set $\mathbf{S} = \{1, 2, \ldots, 100\}$ are divisible by 3 or 5?

Let $D_3$ and $D_5$ be, respectively, the sets of numbers in $\mathbf{S}$ divisible by 3 and by 5. Applying the inclusion-exclusion principle, the answer looks as follows:

$$
|D_3 \cup D_5| = |D_3| + |D_5| - |D_3 \cap D_5|
$$

Note that $D_3 \cap D_5$ consists of the numbers divisible by 15, i.e. $D_{15}$.

The sets $D_3$, $D_5$ and $D_{15}$ themselves can be counted in several ways. One way is to observe that $|D_3| = \left\lfloor \frac{100}{3} \right\rfloor = 33$, $|D_5| = \left\lfloor \frac{100}{5} \right\rfloor = 20$, $|D_{15}| = \left\lfloor \frac{100}{15} \right\rfloor = 6$. So $33 + 20 - 6 = 47$.

The formula for three sets:

$$
|A \cup B \cup C| = |A| + |B| + |C| - |A \cap B| - |A \cap C| - |B \cap C| + |A \cap B \cap C|
$$

How many times each region is counted at each stage of the formula:

![[v2lec04b_p07_venn-inclusion-exclusion.svg]]

## $k$-element combinations of $n$ elements (*kombinacje*)

**The Newton symbol** (*symbol Newtona*), **Newton's binomial coefficient** (*współczynnik dwumianowy Newtona*), is a function of two non-negative integer arguments, defined as:

$$
\binom{n}{k} := \frac{n!}{k!\,(n-k)!}
$$

**Combinations** (*kombinacje*). The notion of a combination of $k$ elements from an $n$-element set does not take order into account, only the content of the set. We already know that any set $S$ containing $n$ elements has $2^n$ subsets.

**Definition.** For $0 \le k \le n$ let $\binom{n}{k}$ be the number of all $k$-element subsets of an $n$-element set.

$$
C(n, k) = \frac{V(n, k)}{k!} = \frac{n!}{k!\,(n-k)!} = \binom{n}{k}
$$

**Proof 1.** Let $S$ be a set having $n$ elements. Consider the following two-stage process of choosing a $k$-term variation without repetition from the set $S$: first we choose a $k$-element subset of $S$ (in one of $\binom{n}{k}$ ways), and then we arrange its elements in some order (in one of $k!$ ways). There are $V(n, k)$ possible outcomes of this process altogether, so applying the product rule (b) gives:

$$
V(n, k) = k!\binom{n}{k}
$$

because there are $\binom{n}{k}$ subsets of cardinality $k$ (of a set of cardinality $n$), and each of them can be ordered in $k!$ ways. Hence,

$$
\binom{n}{k} = \frac{V(n, k)}{k!} = \frac{n!}{k!\,(n-k)!}
$$

**Example:** every $k$-variation has $k!$ "sisters" (i.e. $k!$ orderings of the same elements).

- 2-variations of 3 elements $\{a, b, c\}$: ab ba ac ca bc cb, $6/1 = 6$
- 2-combinations of 3 elements $\{a, b, c\}$: ab ~~ba~~ ac ~~ca~~ bc ~~cb~~, $6/2 = 3$

But order does not matter in combinations, so we divide the number of $k$-variations by the number of sisters with the same elements, i.e. by $k!$.

We will soon present another proof of this formula, but first we define the notion of the *characteristic function of a set* (*funkcja charakterystyczna zbioru*).

### Binary characterisation of the subsets of an arbitrary set (*binarna charakteryzacja podzbiorów*)

**Definition (characteristic function, *funkcja charakterystyczna*)**

Given any set $A$, to each of its subsets $X \subseteq A$ there corresponds a characteristic function $f_A : \wp(A) \longrightarrow \{0, 1\}$ defined as follows:

$$
f_A(X) =
\begin{cases}
1 & \text{if } x \in X \\
0 & \text{if } x \in A \setminus X
\end{cases}
$$

That is, for every $x \in A$ and $X \subseteq A$, the characteristic function $f_A$ assigns 1 if the element belongs to $X$ and zero to those that do not belong to $X$. So to every $X = \{x_1, x_2, \ldots, x_{|A|}\} \subseteq A$ one can assign a characteristic binary string of length $|A|$, since it is the ordered image $f_A[X]$, which can be written as the string $f_A(x_1)f_A(x_2)\ldots f_A(x_{|A|})$. For example, take $A = \{a_1, a_2, a_3, a_4\}$ and $X \subseteq A$ such that $X = \{a_2, a_3\}$. Then $f_A[X] = 0110$.

**Observation:** note that the number of all subsets of cardinality $k$ of a set of cardinality $n$ is equal to the number of all $n$-bit binary strings containing $k$ ones. (Multisets can be represented in a similar way, but more about that later.)

**Proof 2:** In this proof the key role is played by the fact that the number of all subsets of cardinality $k$ of a set of cardinality $n$ is equal to the number of all $n$-bit binary strings containing $k$ ones. So we interpret $\binom{n}{k}$ as the number of all $n$-bit binary strings containing $k$ ones. How many are there? How can we count them? We use the formula for counting all non-equivalent permutations with repeated elements:

$$
\frac{n!}{n_1!\,n_2!}
$$

where $n_1 = k$, the number of ones, and $n_2 = n - k$, the number of zeros. Substituting, we obtain the following expression:

$$
\frac{n!}{k!\,(n-k)!}
$$

The expression above is, of course, by definition equal to $\binom{n}{k}$. This completes the proof. $\square$

**Example.** How many 16-bit binary strings contain exactly seven ones? E.g. 1100010011000101

**Observation:** note that the formula for the Newton symbol is a special case of the formula for counting non-equivalent permutations.

**Example.** How many 5-person teams can be formed from a group of 12 people?

**Example.** A set of 7 distinct points is given on a circle. How many distinct polygons are there whose vertices belong to the given set of points on the circle?

The teacher's picture shows one triangle (dashed) and one quadrilateral (solid) with vertices among the 7 points:

![[v2lec04b_p09_polygons-on-circle.svg|300]]

**Example.** We have a group of 20 people, consisting of 12 women and 8 men. How many 5-person teams can be formed from this group if every team is to have 3 women and 2 men?

## Elementary properties of the Newton symbol (*elementarne własności symbolu Newtona*)

### Symmetry (*symetria*)

$$
\binom{n}{k} = \binom{n}{n-k}
$$

*Algebraic proof:* it is trivial.

*Combinatorial proof:* note that the number of $k$-element subsets of an $n$-element set is equal to the number of complements of these $k$-element subsets. In other words, the number of $n$-bit binary strings containing $k$ ones is equal to the number of $n$-bit binary strings containing $n - k$ zeros.

### Pascal's rule, Pascal's formula (*zasada Pascala, formuła Pascala*)

The Newton symbol satisfies the following **recurrence relation** (*zależność rekurencyjna*); see Pascal's triangle (*trójkąt Pascala*).

$$
\binom{n}{k} = \binom{n-1}{k} + \binom{n-1}{k-1}
$$

*Algebraic proof:* it is relatively simple.

*Combinatorial proof:* the strategy we adopt is to pick an arbitrary element $x$ of the $n$-element set and count (i) all $k$-element subsets containing $x$ and (ii) all $k$-element subsets not containing $x$. And since for every $A \subseteq \{a_1, a_2, \ldots, a_n\}$ either $x \in A$ or $x \notin A$, in this way we count all the $k$-element subsets.

To count **all $k$-element subsets containing $x$**, we include $x$ and count all choices of the remaining $k - 1$ elements from the remaining $n - 1$ elements, which gives $\binom{n-1}{k-1}$.

In turn, to count **all $k$-element subsets not containing $x$**, we count all $k$-element subsets of the $(n-1)$-element set $\{a_1, a_2, \ldots, a_n\} \setminus \{x\}$, of which there are $\binom{n-1}{k}$.

## Advanced combinatorial techniques

1. **Counting permutations with non-adjacent elements** (*permutacje z elementami nie sąsiadującymi*)
2. **Combinations with repetition (the stars & bars technique)**
3. **Counting partitions of a set**
4. **The Dirichlet pigeonhole principle**

### 1. Counting permutations with non-adjacent elements

**Example.** Four apples and seven pears are arranged in a row. How many arrangements are possible such that no apple is next to another apple? How do the answers differ when (a) we do not distinguish the apples and do not distinguish the pears, and when (b) every apple is different and every pear is different?

**Strategy (a very useful model)**

Around each pear we create the possible places for the apples. There are 8 such places and 4 apples, so answer (a) is $\binom{8}{4}$, and answer (b) is $7!\,4!\binom{8}{4}$.

$$
\_\ g\ \_\ g\ \_\ g\ \_\ g\ \_\ g\ \_\ g\ \_\ g\ \_
$$

### 2. Combinations with repetition (*kombinacje z powtórzeniami*), the stars & bars technique

There are many situations in which we would like to compute the number of combinations where elements repeat. **Imagine that from a pastry shop that sells five kinds of cakes we want to buy twelve. How many different dozens can we buy?** Ordinary combinations will not help us here because combinations, being sets, do not distinguish between collections with repeated elements, e.g.

$$
\{a, a, a, a, b, b, c\} = \{a, b, c\}
$$

$$
\{1, 1, 2, 2, 2, 2, 3, 3, 3, 4, 5, 5\} = \{1, 2, 3, 4, 5\}
$$

The appropriate mathematical objects for modelling such problems are **multisets** (*wielozbiory*): sets in which multiple occurrences of an element are allowed. We write them as follows:

$$
\langle a, a, a, a, b, b, c \rangle
$$

And, importantly,

$$
\langle a, a, a, a, b, b, c \rangle \neq \langle a, b, c \rangle
$$

because a multiset is characterised not only by its elements but also by how many times they occur.

**Model: representing multisets (*reprezentacja wielozbiorów*) with *stars & bars***

In combinations with repetition, unlike in combinations, we do not merely choose sets of cardinality $k$ from a set of cardinality $n$; we choose multisets of cardinality $k$ from a set of cardinality $n$. It turns out that there is a characterisation of multisets: just as we showed earlier that binary strings can represent sets, **the *stars & bars* representation method characterises multisets**.

Let us return to our problem. We represent the cakes by stars (*gwiazdki*), and to show the kinds of cakes we use bars (*sztachety*):

$$
{*}{*}{*}\,|\,{*}\,|\,{*}{*}{*}{*}{*}\,|\,|\,{*}{*}{*}
$$

The representation above characterises a multiset of 12 cakes containing 3 cakes of the first kind, one cake of the second kind, 5 cakes of the third kind, 0 cakes of the fourth kind and 3 cakes of the fifth kind. That is, the following multiset:

$$
\langle 1, 1, 1, 2, 3, 3, 3, 3, 3, 5, 5, 5 \rangle
$$

The beauty of this representation is that it reduces counting all multisets of cardinality 12 drawn from 5 kinds to counting the 12-element combinations from a set of cardinality 16 (i.e. $12 + 5 - 1$: 12 stars and 4 bars), that is $\binom{16}{12}$, or equivalently $\binom{16}{4}$.

Hence we have the formula for choosing $k$ elements out of $n$ possible ones, with repetition:

$$
\binom{n + k - 1}{n} = \binom{n + k - 1}{k - 1}
$$

> *Translator's note:* as written, this formula has $n$ = the number of objects chosen (stars) and $k$ = the number of kinds (so $k - 1$ bars), which is how it is used in the cake example ($n = 12$, $k = 5$, giving $\binom{16}{12}$) and in the equation example below ($n = 10$, $k = 4$). With the wording "choose $k$ elements from $n$ kinds" the same formula reads $\binom{n + k - 1}{k} = \binom{n + k - 1}{n - 1}$.

This problem (like all of them) has its symmetric version, e.g. where we ask in how many ways we can give out 12 cakes to 5 children.

**Example**

How many solutions (in non-negative integers) does the following **Diophantine equation** (*równanie diofantyczne*) have, if every $x_i \ge 0$?

$$
x_1 + x_2 + x_3 + x_4 = 10
$$

Solution.

We represent the sum of 10 units by stars and each variable $x_i$ by bars. So, for example, $0 + 3 + 3 + 4 = 10$ can be represented as:

$$
|\,{*}{*}{*}\,|\,{*}{*}{*}\,|\,{*}{*}{*}{*}
$$

And the number of all solutions is:

$$
\binom{10 + 4 - 1}{10} = \binom{13}{10} = 286
$$

### 3. Counting partitions of a set (*zliczanie podziałów zbioru*)

Let us recall our discussion of the **binary characterisation of the subsets of an arbitrary set**, because the discussion below is a generalisation of its idea. Counting binary strings of length $n$ containing $k \le n$ ones is equivalent to counting all subsets of cardinality $k$ of an $n$-element set, i.e. $\binom{n}{k}$. For example, $\binom{10}{4}$:

| 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| **1** | **0** | **0** | **1** | **0** | **1** | **1** | **0** | **0** | **0** |

The binary string above determines the set $\{1, 4, 6, 7\}$.

Consider the following questions:

**i)** How many partitions of a 10-element set into subsets of sizes 4, 3, 2, 1 are there?

$$
\frac{10!}{4!\,3!\,2!\,1!} = \binom{10}{4}\binom{6}{3}\binom{3}{2}\binom{1}{1}
$$

**How does it work?** Imagine that our partition consists of the sets $A, B, C, D$, of cardinalities 4, 3, 2, 1 respectively. Next, imagine a 10-element string over the alphabet $\{A, B, C, D\}$, where the number of occurrences of a given symbol equals the number of elements of the subset of $\{1, 2, \ldots, 9, 10\}$ with the same name as the symbol.

Example strings: $AAAABBBCCD$, $CABCABDAAB$.

Let the position of each symbol in the string determine the element that this symbol assigns to the set of the same name. For example, the following string corresponds to the partition $\{\{1, 2, 3, 4\}, \{5, 6, 7\}, \{8, 9\}, \{10\}\}$:

| 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| A | A | A | A | B | B | B | C | C | D |

While the following string corresponds to the partition $\{\{2, 5, 8, 9\}, \{3, 6, 10\}, \{1, 4\}, \{7\}\}$:

| 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| C | A | B | C | A | B | D | A | A | B |

**ii)** How many partitions of a 10-element set into subsets of sizes 4, 2, 2, 2 are there?

Adopting a convention similar to the previous example, here we consider strings over the alphabet $\{A, B, C, D\}$, where $A$ has 4 elements and each of the others has 2 elements (in the original the pairs are highlighted in colour; here they are in bold).

| 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| A | A | A | A | **B** | **B** | **C** | **C** | **D** | **D** |

$BB = \{5, 6\}$, $CC = \{7, 8\}$, $DD = \{9, 10\}$

This gives the partition $\{\{1, 2, 3, 4\}, \{5, 6\}, \{7, 8\}, \{9, 10\}\}$.

Note that every permutation of the pairs **BB**, **CC** and **DD** gives us the same partition. E.g.:

| 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| A | A | A | A | **C** | **C** | **D** | **D** | **B** | **B** |

| 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| A | A | A | A | **D** | **D** | **B** | **B** | **C** | **C** |

And since there are $3!$ such permutations, we must divide the final result by $3!$ to avoid counting identical partitions again.

$$
\frac{10!}{4!\,2!\,2!\,2!\,3!} = \frac{\binom{10}{4}\binom{6}{2}\binom{4}{2}\binom{2}{2}}{3!}
$$

**iii)** How many partitions of an $n$-element set into non-empty subsets of sizes $n_1, n_2, n_3, n_4, n_5$ are there, such that $a n_1 + b n_2 + c n_3 + d n_4 + e n_5 = n$, where $a, b, c, d, e \in \mathbb{N}$ (that is, $a$ blocks of size $n_1$, $b$ blocks of size $n_2$, and so on)?

$$
\frac{n!}{a!\,(n_1!)^a\; b!\,(n_2!)^b\; c!\,(n_3!)^c\; d!\,(n_4!)^d\; e!\,(n_5!)^e}
$$

If we were interested in **ordered partitions** (*podziały uporządkowane*) in question (iii), the result would not include the division by the number of permutations of the sets of the same size occurring in the partition. That is:

$$
\frac{n!}{(n_1!)^a\,(n_2!)^b\,(n_3!)^c\,(n_4!)^d\,(n_5!)^e}
$$

**Example.** **(a) Ordered partition.** In how many ways can 19 students be divided into 5 teams, including 2 teams of 5 people and 3 teams of 3 people, so that each team studies a different one of 5 given topics?

$$
\frac{19!}{(5!)^2\,(3!)^3}
$$

Here we interpret each place in the ordered 5-tuple as a different topic, e.g.

$$
\left((a_3)_{t_1},\ (b_5)_{t_2},\ (c_3)_{t_3},\ (d_3)_{t_4},\ (e_5)_{t_5}\right)
$$

where $a_n$, $b_m$ are some teams, with $n$ and $m$ elements respectively.

**(b) Unordered partition** (*podział nieuporządkowany*). And now, in how many ways can the students from part (a) be divided if each of the five teams is to study the same topic?

$$
\frac{19!}{(5!)^2\,(3!)^3\,2!\,3!}
$$

Because now the order is not important: there is one topic, i.e. $\{a_3, b_5, c_3, d_3, e_5\}$.

### 4. The Dirichlet pigeonhole principle (*zasada szufladkowa Dirichleta*)

The Dirichlet pigeonhole principle (*zasada szufladkowa Dirichleta*, literally "the drawer principle"), also known as the "pigeonhole" principle, is an important (logical) tool in combinatorics, named after the German mathematician Peter Gustav Lejeune Dirichlet. This principle lets us understand certain properties of the distribution of elements into categories or drawers when the number of elements is greater than the number of categories.

> The ordinary **Dirichlet pigeonhole principle** states that if we put $m$ objects into $n$ boxes or drawers and $m > n$, then some box will receive more than one object.

In other words, if we have more elements to place than there are categories, then at least one category will have to contain more than one element.

In the context of functions, the Dirichlet principle can be formulated as follows.

**Definition:** For any sets $A$ and $B$ such that $|A| > |B|$, and for any (total, not partial) function $f : A \longrightarrow B$, the function $f$ cannot be one-to-one (*różnowartościowa*).

**Definition:** Let a function $f : A \longrightarrow B$ be given, where $A$ and $B$ are finite sets satisfying the inequality $|A| > n|B|$. Then for at least one $b \in B$, its preimage (*przeciwobraz*) $f^{-1}[b]$ has more than $n$ elements.

**Example:** In a drawer we have white and black socks. Without looking, what is the smallest number of socks we must take out of the drawer to be sure that we have at least one matching pair?

**Example:** Is it true that it is always possible to choose three numbers from the set $\{1, 2, 3, \ldots, 2024\}$ so that the difference of two of the chosen numbers is even?

**Example:** In a group of 15 people, must there be at least two who were born in the same month?

**Example:** Is it true that it is always possible to choose 6 numbers from the set $\{1, 2, 3, \ldots, 2024\}$ so that the difference of two of the chosen numbers is divisible by 5?

**Example:** Let $A$ be a 10-element subset of the set $\{1, 2, 3, \ldots, 50\}$. Show that $A$ has two different 5-element subsets with equal sums of elements. (Work through the example on the board.)

## Additional exercises and examples

**Question:** In the context of sets, what is the value of this sum?

$$
\sum_{k=0}^{n} \binom{n}{k} = \ ?
$$

**Theorem:**

$$
\sum_{k=0}^{n} \binom{n}{k} = 2^n
$$

**Proof:**

Base step (*krok podstawowy*): $\binom{0}{0} = \frac{0!}{0!\,0!} = 2^0$.

Inductive step (*krok indukcyjny*):

Assume that the above holds for $n = k$, and for all $i \in \mathbb{Z}$, $0 < i < k$, i.e.

$$
\binom{k}{0} + \binom{k}{1} + \ldots + \binom{k}{k} = 2^k
$$

Note that $\binom{k}{0} = \binom{k+1}{0}$ and $\binom{k}{k} = \binom{k+1}{k+1}$.

Applying Pascal's rule, it follows that:

$$
\binom{k+1}{0} + \binom{k+1}{1} + \binom{k+1}{2} + \ldots + \binom{k+1}{k} + \binom{k+1}{k+1}
$$

$$
= \binom{k+1}{0} + \binom{k}{0} + \binom{k}{1} + \binom{k}{1} + \binom{k}{2} + \ldots + \binom{k}{k-1} + \binom{k}{k} + \binom{k+1}{k+1}
$$

$$
= \binom{k}{0} + \binom{k}{0} + \binom{k}{1} + \binom{k}{1} + \binom{k}{2} + \ldots + \binom{k}{k-1} + \binom{k}{k} + \binom{k}{k}
$$

$$
= 2 \cdot \sum_{i=0}^{k} \binom{k}{i}
$$

$$
= 2 \cdot 2^k
$$

$$
= 2^{k+1}
$$

$\square$

## Discussion of combinations and cardinalities of sets

We are given a set $A$ of cardinality $n$. So, as we know, it has $n$ elements. Now take the set $P(A)$ of all subsets of $A$ and count how many times in total all the elements of $A$ occur among all the elements of $P(A)$. The total number of instances of elements of $A$ in each subset of $A$.

Prove that the following equality holds:

- Method 1: Mathematical induction
- Method 2: Identify this number and give two justifications for it ("two ways of counting").

$$
\binom{n}{1} + 2\binom{n}{2} + 3\binom{n}{3} + \ldots + n\binom{n}{n} = \sum_{k=1}^{n} k\binom{n}{k} = n\,2^{n-1}
$$

*(The following two paragraphs are in English in the original.)*

LHS is easy: we multiply the number of sets containing $k$ elements by $k$ to give us the number of all element instances in all those sets. And we count this for each cardinality from 1 to $n$.

RHS: How many times does some element $x$ appear in $P(A)$, where $A$ has cardinality $n$? We can first consider all the subsets of $A$ without $x$. There are $2^{n-1}$ of them, and next we imagine adding $x$ to each, e.g. adding $x$ to $\{\}$ yields $\{x\}$, adding $x$ to $\{a, b, c\}$ yields $\{a, b, c, x\}$. So $x$ appears in $2^{n-1}$ subsets of $A$. Now in a similar way count the instances of the remaining $n - 1$ elements. So the resulting number of instances of elements appearing in all the subsets of $A$ is $n\,2^{n-1}$, as required.
