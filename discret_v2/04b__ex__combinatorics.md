# Discrete Mathematics (dr Popieluch): Exercises 4b, Combinatorics and Counting Methods

> Translated from `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`, pages 8 to 17 (chapter "4. Kombinatoryka i metody zliczania").

> **Notes on this translation:**
> - The teacher's numbering restarts in every sub-section and sometimes repeats (for example there are two exercises "25." and two "6."). The numbering is kept exactly as in the sheet; the sub-section headings tell them apart.
> - In the sheet some answers and hints are printed in light grey. They are marked here as *Teacher's answer* or *Teacher's hint*. A few of them were written in English in the original and are reproduced as they are, with only small typos fixed.
> - Worked solutions for every exercise are in `04b__sol__combinatorics.md`.

## 4. Combinatorics and counting methods (topics for two lectures)

- Permutations, variations, combinations
- Counting through the complement of a set, the inclusion-exclusion principle
- Combinations with repetition (the stars and bars method), partitions of a set
- The pigeonhole principle (Dirichlet's principle)

## Permutations, variations, combinations

### 1. Warm-up exercises

(a) How many 5-digit integers are there?

(b) How many passwords of length 5 can be made from the (16) symbols of the hexadecimal system?

(c) In how many ways can the following series of actions be performed: toss a coin 10 times, then roll a die 10 times, then pick a card from a deck of playing cards?

(d) In how many different ways can 10 people be arranged on 10 chairs placed in a row?

(e) In how many different ways can 10 people be arranged on 4 chairs?

(f) How many different permutations of the letters of the word MISSISSIPPI are there?

(g) How many 16-bit binary strings contain exactly 7 ones?

(h) How many 16-bit binary strings contain at most 3 ones?

(i) How many 16-bit binary strings contain at least 1 one?

(j) How many natural numbers in the set $\{1, 2, \ldots, 100\}$ are divisible by 3 or by 7?

(k) A drawer contains white, red and green socks. Without switching on the light, how many socks must you take out to be sure that you have a matching pair?

(l) Let $S$ be the set of all sequences of length ten made of the digits 0, 1 and 2. For example, the sequence 0211012201 belongs to $S$.

- (i) How many elements does the set $S$ have?
- (ii) How many sequences in $S$ have exactly 3 zeros and 7 ones?
- (iii) How many sequences in $S$ have exactly 3 zeros, 4 ones and 3 twos?
- (iv) How many sequences in $S$ have exactly 3 zeros?
- (v\*) How many sequences in $S$ have at least 1 zero, at least 1 one and at least 1 two?

### 2.

In how many ways can the letters of the word KOMPUTER be arranged in a row

- a) if the letters K, O and M must stay next to each other in this order?
- b) if the letters K, O and M must stay next to each other in any order?
- c) if the letters K and O are not next to each other?
- d) if no two of the letters K, O and M are next to each other?

### 2.1

In how many different ways can the letters of the word WIELKOPOLSKA be arranged in a row so that the letters O are not next to each other? (Hint: it is worth trying the method of counting the complement of the required set.)

### 3.

Bolek and Lolek take seats in the same, empty row of a cinema. The row has 20 seats. In how many ways can they do this if they sit anywhere?

### 4.

(a) How many four-digit numbers can be formed using only the digits 3, 4, 5, 6 and 7?

(b) How many of the numbers from part (a) have some repeated digits?

(c) How many of the numbers from part (a) are even?

(d) How many of the numbers from part (a) are greater than 5000?

### 5.

Two sets are given: $X = \{a, b, c\}$ and $Y = \{1, 2, 3, 4, 5, 6, 7, 8\}$.

(a) How many injective (one-to-one) functions are there that are defined on the set $Y$ and take values in the set $X$?

(b) How many injective functions are there that are defined on the set $X$ and take values in the set $Y$? *Teacher's answer:* $8 \cdot 7 \cdot 6$

(c) How many functions in total are there that are defined on the set $X$ and take values in the set $Y$? *Teacher's answer:* $8^3$

### 6.

If there are 25 stations on a railway line, how many single one-way tickets must be printed so that a passenger can travel from every station to every other station?

### 7.

We consider all ten-digit natural numbers whose decimal notation may contain only the digits 1, 2, 3, where the digit 1 appears exactly three times. Justify that there are 15 360 such numbers.

### 8.

How many 8-digit numbers are there in which the first digit is odd and exactly three zeros appear?

### 9.

How many 8-digit numbers are there in which the consecutive digits form a decreasing sequence?

### 10\*.

Four apples and seven pears are arranged in a row. How many arrangements are possible in which no apple is next to another apple?

### 11\*.

From the numbers of the set $\{1, 2, 3, 4, 5, 6, 7, 9\}$ (which has 8 elements) we form eight-element sequences in which the numbers do not repeat. How many sequences can be formed in which no two even numbers are next to each other?

*Teacher's answer (originally in English):* We consider the odd numbers, of which there are 5 in total, and consider them spread out with spaces between them, like so (\_ denotes a space and o(k) denotes the odd numbers): \_o1\_o2\_o3\_o4\_o5\_. Those spaces (of which there are 6) are where we can place the remaining 3 even numbers. So there are $C(6,3)$ ways to place the 3 even numbers. We multiply that number by $3!$ to account for all their permutations, and finally we multiply that by $5!$ to account for all permutations of the odd numbers. Hence the answer is: $C(6,3) \cdot 3! \cdot 5!$.

### 12\*.

We have 10 people and 10 chairs. In how many different ways can all 10 people be seated when the chairs are placed in a circle? (NB: a circle has no beginning or end, unlike a row or a line.)

### 13.

7 points have been marked on a circle.

a) How many triangles are there whose vertices are three of these points on the circle?

b) How many polygons in total are there whose vertices are chosen from these points on the circle?

![[v2ex04b_p10_circle-seven-points.svg|300]]

### 14.

In the figure below, how many pairs of small squares are there that do not share a side?

![[v2ex04b_p10_cross-squares.svg|260]]

### 15\*.

A bag contains 20 balls, 4 balls of each of 5 colours. Each of the 20 balls is numbered. 3 balls are taken out of the bag (at once, 3 at a time). In how many ways can 3 balls be taken out of the bag so that each is of a different colour?

*Teacher's answer (originally in English):* $C(5,3) \cdot 4^3$. Explanation: first we choose one ball of some colour from the 4 of that colour. This can be done in $C(4,1)^3$ ways, which is equal to $4^3$. Next, there are $C(5,3)$ ways of choosing the 3 different colours out of 5.

### 16. (Homework)

How many shortest paths (that is, only steps to the right and upwards) are there between point A and point B? How many shortest paths between point A and point B pass through point C?

![[v2ex04b_p11_grid-paths.svg|320]]

(The thick line is one example of such a path.)

### 17.

In how many ways can the letters of the word MRĄGOWO be arranged in a row so that the letters O are not next to each other? (Hint: it is worth trying the method of counting the complement of the required set.)

### 18.

In a chess tournament every player played exactly one game against every other player. In total 120 games were played. How many players took part in the tournament?

### 19.

At a party everyone shook hands with every other person. In total there were 66 handshakes. How many people were at the party?

### 20.

A fruit basket contains $n$ apples and 6 pears. If there are 150 ways of choosing two apples together with two pears, how many apples are in the basket?

### 21.

How many teams of 7 people chosen from a group of 12 people can be formed?

### 22.

How many teams of 5 people chosen from a group of 12 people can be formed, assuming that

- a) two of them, Alicja and Beata, do not want to be in the same team?
- b) Ania and Beata from the group of 12 insist on working as a pair (so each team must contain both of them or neither)?

### 23.

In a group of 12 people there are 7 women and 5 men.

- a) How many 5-person teams can be formed that contain 2 women and 3 men?
- b) How many 5-person teams can be formed that contain at least 1 man?
- c) How many 5-person teams can be formed that contain at most 1 man?

### 25.

An urn contains 27 balls of two colours. It is known that among any 13 balls taken from the urn there is at least one black ball, and among any 16 balls there is at least one white ball. How many white balls are in the urn?

### 25. (second exercise with this number)

How many triangles are there in the picture?

![[v2ex04b_p12_triangle-lines.svg|380]]

### Distributing chocolates (unnumbered)

- In how many ways can 20 *identical* chocolates be distributed among three children?
- In how many ways can 20 *identical* chocolates be distributed among four children so that each child receives exactly 5 chocolates?
- In how many ways can 20 *different* chocolates be distributed among four children so that each child receives exactly 5 chocolates?
- In how many ways can 20 *identical* chocolates be distributed among four children?
- In how many ways can 20 *identical* chocolates be distributed among four children so that each child receives at least one chocolate?

## Partitions of a set and combinations with repetition

### 1.

Pola is to choose six cookies for her plate from a table that holds only chocolate, oatmeal and nut cookies. There are at least six cookies of each of these three kinds on the table. How many different sets of six cookies can Pola choose?

### 2.

How many solutions (in non-negative integers) does the following Diophantine equation have:

$$
x_1 + x_2 + x_3 + x_4 + x_5 = 13
$$

- a) if every $x_i \geq 0$?
- b) if every $x_i \geq 1$? If one $x_i \geq 1$?
- c) if one $x_i \geq 5$?
- d) if three of them, $x_i, x_j, x_k \geq 2$?

### 3.

Twelve identical letters are to be dropped into four different post boxes.

(a) In how many ways can this be done?

(b) How many ways are possible if each of the boxes must receive at least two letters?

### 4.

How many different mixes of 10 sweets can be obtained if we have 4 kinds of sweets available in unlimited quantities?

### 5. (Nice question: Homework)

(a) In how many ways can 14 objects be placed in 3 boxes so that one of the boxes contains at least 8 objects? *Teacher's answer:* $\binom{8}{2} \cdot 3 = 84$

(b) In how many ways can 14 objects be placed in 3 boxes so that none of the boxes contains more than 7 objects? (Hint: the answer to part (a) may be useful.) *Teacher's answer:* $\binom{16}{2} - 84 = 36$

(c) How many numbers between 0 and 999 have digit sum equal to 20? (Hint: each of the digits must be at least 2. The strategy from part (b) can be used.)

### 6.

We have 6 identical balls and 6 (different) boxes numbered from 1 to 6. In how many ways can these 6 balls be distributed among these boxes? We assume that boxes may be empty.

### 7.

For his birthday, Grześ is preparing parcels with toys for his friends. If the toy shop sells only 4 kinds of toys and Grześ intends to give away 6 parcels, with one toy in each parcel, how many different combinations of packed toys can he prepare?

### 8.

We roll four dice at the same time. How many different sets of numbers can we obtain? (Note: in the previous exercise the sequences $(2,5,5,5)$ and $(5,5,2,5)$ are different; here we have the same set of numbers: one "two" and three "fives".)

### 9\*. Homework.

How many (i) binary and (ii) ternary sequences of length 200 contain exactly 100 zeros in 7 runs? A run of zeros is a block of zeros that is not preceded by a zero and not followed by a zero.

## Partitions of sets

### 1.

How many (a) ordered partitions and (b) unordered partitions are there of a set with $2n$ elements into two sets of $n$ elements each?

*Teacher's answer:*

$$
\text{(a)}\ \binom{2n}{n} = \frac{(2n)!}{n!\,n!} \qquad\qquad \text{(b)}\ \frac{\binom{2n}{n}}{2!} = \frac{(2n)!}{n!\,n!\,2!}
$$

### 2.

In how many ways can 4 disjoint committees (for different matters) be formed from people chosen from a group of 15, if two of them must have 3 members, one must have 5 members, and one must have 4 members?

*Teacher's answer:*

$$
\frac{15!}{3!\,3!\,5!\,4!}
$$

The ordering here comes from the fact that we have 4 different committees for which the order matters. For example, each committee is responsible for something different, e.g. Committee 1 (for student affairs), Committee 2 (for ...), Committee 3 (for ...), Committee 4 (for ...), where the place in the order defines the role of the committee, i.e. $(a, b, c, d)$.

### 3.

16 teams take part in a tournament. In how many ways can these teams be put together into 8 pairs?

*Teacher's answer:*

$$
\frac{15!}{8!\,(2!)^8}
$$

Here the pairings are naturally modelled by unordered pairs, i.e. $\{d_5, d_{12}\}$.

### 4.

How many different signals can be formed by placing next to each other, in a vertical column, nine flags, of which 3 are white, 2 are red and 4 are blue?

### 22.

3 committees consisting of 3, 4 and 5 people respectively are to be chosen from a group of 15 people.

(a) How many such sets of committees can be formed if no person may work on more than one committee? *Teacher's answer:* $\binom{15}{3}\binom{12}{4}\binom{8}{5}$

(b) How many such sets of committees can be formed if there are no restrictions? *Teacher's answer:* $\binom{15}{3}\binom{15}{4}\binom{15}{5}$

### 23.

How many 10-person committees with 3-person subcommittees can be formed from a group of 20 people?

### 24\*\*.

How many binary sequences of length $n$ are there in which exactly $k$ ones appear, such that no two ones stand next to each other? (We assume there are more zeros than ones.) This is analogous to the previous exercise (with the apples and pears), a generalisation of it.

### 25\*\*.

Compute how many seven-digit natural numbers there are whose decimal notation contains exactly three digits 1 and exactly two digits 2. (Hint: consider 3 main cases.)

## The pigeonhole principle (Dirichlet's principle)

### 4.

Show that among any 11 natural numbers there are two whose units digits are equal.

### 6.

Vera has 5 kinds of socks in her wardrobe: 10 white socks, 10 black socks, 10 yellow socks, 10 blue socks and 10 red socks.

a) How many socks must Vera take out of the wardrobe to be guaranteed one pair of socks of any colour?

b) How many socks must she take out to guarantee two socks of different colours?

c) How many socks must Vera take out to guarantee two pairs of different colours? For example WW and BB, or YY and RR, etc.

d) Two pairs of any colours, different or the same, e.g. WW and BB, or WW and WW, etc.

*Teacher's answer:* a) 6, b) 11, c) 15, d) 8

### 6. (second exercise with this number)

35 crates with 4 different varieties of apples were delivered to a shop. Each crate contained apples of one variety only. Is there, in this delivery, a set of nine crates of apples of the same variety? (Hint: the pigeonhole principle.)

### 7. (Homework)

Let $A$ be a subset of the set $\{1, 2, 3, \ldots, 149, 150\}$ consisting of 25 numbers. Show that there is a pair of 2-element subsets of $A$ having the same sum (for example, the pairs $\{3, 89\}$ and $\{41, 51\}$ have the same sum, namely 92).

### 8.

The set $\{1, 2, 3, \ldots, 100\}$ is given. Is it true that if we choose any 6 numbers from this range, then at least one of the pairs always gives a difference divisible by 5? Justify your answer.

### 9.

Let $n_1, n_2, n_3$ be distinct positive integers. Show that at least one of the numbers $n_1$, $n_2$, $n_3$, $n_1 + n_2$, $n_2 + n_3$ or $n_1 + n_2 + n_3$ is divisible by 3.

### 10.

Five integers are chosen at random from $\{1, 2, \ldots, 2023\}$. What is the probability that two of the chosen numbers give a difference divisible by 4? (Hint: the pigeonhole principle, and properties of the equivalence classes of congruence mod $n$.)

### 8.1.

Is there a graph with $n$ vertices in which every vertex has a different degree?

### 8.

Prove that in a group of 2024 people at least 2 people have the same number of acquaintances (person A knows person B if and only if person B knows person A).

*Teacher's solution:* Questions 8 and 8.1 are essentially the same. We use the pigeonhole principle. We express the solution in the language of simple graphs. We have $n$ vertices. Note that the largest possible degree is $n - 1$. Moreover, if this graph has a vertex of that degree, then at the same time there cannot be a vertex of degree 0. So we have $n$ vertices but only $n - 1$ possible degrees, i.e. $1, 2, \ldots, n - 1$. Hence it follows from the pigeonhole principle that at least 2 vertices have the same degree.

### 9\*.

The party acquaintance problem. How many people must be at a party to guarantee that 3 of them all know each other or 3 of them all do not know each other?

### 10.

With 82 crayons (in 9 colours?), can one always choose a set of 10 crayons of the same colour or of all different colours?

### 11.

Prove that in a set of 30 crayons in the colours red, green, blue and orange there must be at least 10 red, or 8 green, or 8 blue, or 7 orange crayons. *Teacher's hint:* let us try to count what we get if we choose an arrangement that minimally fails the condition.

### 12.

Socks again! 😊 A drawer holds four socks of each of the 7 colours of the rainbow (ROYGBIV). How many socks must we take out to be sure that we have taken four of the same colour?

### 13. (pasted from another source)

Let $n_1$, $n_2$ and $n_3$ be distinct positive integers. Show that at least one of the numbers $n_1$, $n_2$, $n_3$, $n_1 + n_2$, $n_2 + n_3$ or $n_1 + n_2 + n_3$ is divisible by 3. *Hint:* using the function $f = \mathrm{MOD}\ 3$, map the set $\{n_1,\ n_1 + n_2,\ n_1 + n_2 + n_3\}$ into $\mathbb{Z}_3$.

### 13.

The set $S = \{3, 4, 5, 6, 7, 8, 9, 10, 11, 12\}$ is given. Suppose 6 numbers are chosen from $S$. Must there be a pair among the chosen numbers whose sum is 15?

### 15.

At a certain university a group has 40 students. It is known that everyone in this group is in the age range 17 to 34 inclusive. You want to bet that the class contains at least $n$ students of the same age. What is the largest value of $n$ that guarantees winning the bet?

### 16.

Let $a_1, a_2, a_3, \ldots, a_n$ be a sequence of $n$ integers, none of which is divisible by $n$. Prove that there exist $a_i, a_k$ with $i \neq k$ such that $a_i - a_k$ is divisible by $n$.

*Note from the teacher (originally in English):* These two examples could be used in the lecture.

### 12\*. (originally in English)

(a) Suppose $a_1, a_2, \ldots, a_n$ is a sequence of $n$ integers none of which is divisible by $n$. Show that at least one of the differences $a_i - a_j$ (for $i \neq j$) must be divisible by $n$.

*Teacher's answer:* All integers can be partitioned into $n$ mod-$n$ equivalence classes. If the set does not contain integers of the form $kn$ (for some integer $k$), then we are only considering (at most) the $n - 1$ remaining mod-$n$ equivalence classes. So in a worst case scenario we can choose $n - 1$ integers, one from each of the $n - 1$ equivalence classes, and we have one more to choose, which will have to be from one of those classes, hence congruent to one of them mod $n$. QED

(b) (VERY NICE) Show that every finite sequence $\{x_n\}$: $x_1, x_2, \ldots, x_n$ of $n$ integers has a consecutive subsequence $x_{i+1}, x_{i+2}, \ldots, x_j$ whose sum is divisible by $n$. (For instance, the sequence 3, 4, 17, 7, 16 has the consecutive subsequence 17, 7, 16 whose sum is divisible by 5.) The answer is a corollary of the answer to (a).

*Teacher's proof:* We have two main cases.

Case 1: For each $k = 1, 2, 3, \ldots, n$ let $a_k = x_1 + x_2 + \ldots + x_k$. If for some $k$ the sum $a_k$ is divisible by $n$, then we are done, since the answer is just the subsequence $x_1, x_2, \ldots, x_k$.

Case 2: If no such sum is divisible by $n$, then we have $n$ numbers (partial sums) distributed among $n - 1$ equivalence classes mod $n$ (because in case 2 we exclude the equivalence class $[0]$). That is, we have the following $n$ numbers:

$$
a_1, \quad a_1 + a_2, \quad a_1 + a_2 + a_3, \quad \ldots, \quad a_1 + a_2 + a_3 + \ldots + a_n
$$

By the pigeonhole principle at least two of those sums must be congruent mod $n$, which means that their difference is divisible by $n$, and this gives us the desired subsequence. For instance, let $j, k$ be such that $j \leq k$ and $a_j$ and $a_k$ are congruent mod $n$; then $a_k - a_j$ is divisible by $n$, and $a_k - a_j$ is the sum of a consecutive block of $\{x_n\}$. QED

## Additional harder combinatorics exercises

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
