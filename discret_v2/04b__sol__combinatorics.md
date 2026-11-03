# Discrete Mathematics (dr Popieluch): Solutions 4b, Combinatorics and Counting Methods

> Worked solutions written by Claude, not by the teacher. Check them against your class notes.

> Solutions to `04b__ex__combinatorics.md` (exercise sheet `pdf/Matematyka Dyskretna (ĆWICZENIA KOMPLET) 2026.pdf`, pages 8 to 17). The numbering and sub-section headings follow the exercise file. Every numeric answer below was also checked by a brute-force computer count (or, for the very large numbers, by brute force on smaller cases of the same formula).

Notation: $\binom{n}{k} = C(n,k) = \dfrac{n!}{k!\,(n-k)!}$, and $V(n,k) = \dfrac{n!}{(n-k)!}$ is the number of $k$-element variations (ordered selections without repetition).

## Permutations, variations, combinations

### 1. Warm-up exercises

**(a)** A 5-digit number has a first digit from $1, \ldots, 9$ and four further digits from $0, \ldots, 9$:

$$9 \cdot 10^4 = \mathbf{90\,000}.$$

(If negative integers are counted too, the answer doubles to $180\,000$.)

**(b)** Each of the 5 positions independently takes one of 16 symbols: $16^5 = \mathbf{1\,048\,576}$.

**(c)** Product rule: $2^{10}$ outcomes for the coins, $6^{10}$ for the die, $52$ for the card:

$$2^{10} \cdot 6^{10} \cdot 52 = \mathbf{3\,219\,702\,939\,648}.$$

**(d)** $10! = \mathbf{3\,628\,800}$.

**(e)** We fill 4 chairs in order: $V(10,4) = 10 \cdot 9 \cdot 8 \cdot 7 = \mathbf{5040}$.

**(f)** MISSISSIPPI has 11 letters: M once, I four times, S four times, P twice:

$$\frac{11!}{1!\,4!\,4!\,2!} = \mathbf{34\,650}.$$

**(g)** Choose the positions of the 7 ones: $\binom{16}{7} = \mathbf{11\,440}$.

**(h)** $\binom{16}{0} + \binom{16}{1} + \binom{16}{2} + \binom{16}{3} = 1 + 16 + 120 + 560 = \mathbf{697}$.

**(i)** Complement: all strings minus the all-zero string, $2^{16} - 1 = \mathbf{65\,535}$.

**(j)** Inclusion-exclusion with $D_3$, $D_7$ the multiples of 3 and of 7, and $D_3 \cap D_7 = D_{21}$:

$$|D_3 \cup D_7| = \left\lfloor \tfrac{100}{3} \right\rfloor + \left\lfloor \tfrac{100}{7} \right\rfloor - \left\lfloor \tfrac{100}{21} \right\rfloor = 33 + 14 - 4 = \mathbf{43}.$$

**(k)** There are 3 colours (3 "boxes"). With 3 socks we might have one of each colour; the 4th sock must repeat a colour. Answer: $\mathbf{4}$.

**(l)**

- (i) $|S| = 3^{10} = \mathbf{59\,049}$.
- (ii) With 3 zeros and 7 ones there are no twos; choose the zero positions: $\binom{10}{3} = \mathbf{120}$.
- (iii) $\dfrac{10!}{3!\,4!\,3!} = \mathbf{4200}$.
- (iv) Choose the 3 zero positions, then each of the other 7 positions is a 1 or a 2: $\binom{10}{3} \cdot 2^7 = 120 \cdot 128 = \mathbf{15\,360}$.
- (v\*) Inclusion-exclusion. Let $A_d$ be the set of sequences with no digit $d$. Then $|A_d| = 2^{10}$, $|A_d \cap A_e| = 1$, $|A_0 \cap A_1 \cap A_2| = 0$, so

$$3^{10} - 3 \cdot 2^{10} + 3 \cdot 1 - 0 = 59\,049 - 3072 + 3 = \mathbf{55\,980}.$$

### 2. KOMPUTER

The word has 8 different letters.

- **a)** Glue KOM into one block (in this fixed order). We arrange 6 objects: $6! = \mathbf{720}$.
- **b)** The block can be internally ordered in $3!$ ways: $3! \cdot 6! = \mathbf{4320}$.
- **c)** Complement: arrangements with K and O adjacent are $2 \cdot 7!$ (the block KO or OK, plus 6 other letters). So $8! - 2 \cdot 7! = 40\,320 - 10\,080 = \mathbf{30\,240}$.
- **d)** First arrange the other 5 letters P, U, T, E, R: $5!$ ways. They create 6 gaps (including both ends). Put K, O, M into 3 different gaps, in order: $V(6,3) = 6 \cdot 5 \cdot 4 = 120$. Total $5! \cdot 120 = \mathbf{14\,400}$.

### 2.1 WIELKOPOLSKA

Letters: W, I, E, L, K, O, P, O, L, S, K, A, i.e. 12 letters with L, K and O each appearing twice.

All arrangements: $\dfrac{12!}{2!\,2!\,2!} = 59\,875\,200$.

Arrangements with the two O's adjacent: glue OO into one block, leaving 11 objects with L and K doubled: $\dfrac{11!}{2!\,2!} = 9\,979\,200$.

Answer: $59\,875\,200 - 9\,979\,200 = \mathbf{49\,896\,000}$.

### 3. Bolek and Lolek

Bolek chooses one of 20 seats, Lolek one of the remaining 19: $20 \cdot 19 = \mathbf{380}$.

### 4. Four-digit numbers from the digits 3, 4, 5, 6, 7

- **(a)** Repetition allowed: $5^4 = \mathbf{625}$.
- **(b)** Complement: numbers with all digits different are $5 \cdot 4 \cdot 3 \cdot 2 = 120$, so $625 - 120 = \mathbf{505}$.
- **(c)** The last digit must be 4 or 6: $5^3 \cdot 2 = \mathbf{250}$.
- **(d)** The first digit must be 5, 6 or 7 (every such number is above 5000, since 5000 itself cannot be written with these digits): $3 \cdot 5^3 = \mathbf{375}$.

### 5. Functions between $X = \{a, b, c\}$ and $Y = \{1, \ldots, 8\}$

- **(a)** An injection $Y \to X$ would need $|Y| \leq |X|$, but $8 > 3$. By the pigeonhole principle there are $\mathbf{0}$ such functions.
- **(b)** $V(8,3) = 8 \cdot 7 \cdot 6 = \mathbf{336}$ (agrees with the teacher's $8 \cdot 7 \cdot 6$).
- **(c)** Each of the 3 elements of $X$ is sent to one of 8 values: $8^3 = \mathbf{512}$ (agrees with the teacher).

### 6. Railway tickets

A ticket is an ordered pair (from, to) of different stations: $V(25,2) = 25 \cdot 24 = \mathbf{600}$.

### 7. Ten-digit numbers from the digits 1, 2, 3 with exactly three 1's

Choose the 3 positions of the digit 1: $\binom{10}{3} = 120$. Each of the remaining 7 positions holds a 2 or a 3: $2^7 = 128$. No leading-zero problem arises. So

$$\binom{10}{3} \cdot 2^7 = 120 \cdot 128 = 15\,360. \qquad \checkmark$$

### 8. Eight-digit numbers with an odd first digit and exactly three zeros

- First digit: odd, $5$ choices (and automatically non-zero).
- Positions of the three zeros among the remaining 7: $\binom{7}{3} = 35$.
- The remaining 4 positions hold non-zero digits: $9^4 = 6561$.

$$5 \cdot 35 \cdot 6561 = \mathbf{1\,148\,175}.$$

### 9. Eight-digit numbers with strictly decreasing digits

A strictly decreasing sequence of 8 digits is determined by the *set* of digits used, i.e. by an 8-element subset of $\{0, \ldots, 9\}$ (written in decreasing order). The first digit is the largest, so it is never 0. Answer: $\binom{10}{8} = \mathbf{45}$.

### 10\*. Four apples and seven pears, no two apples adjacent

Place the 7 pears in a row; they create 8 gaps (including both ends). Choose 4 different gaps for the apples: $\binom{8}{4} = \mathbf{70}$ (treating apples as identical and pears as identical, which is the natural reading; compare exercise 24\*\*).

If all fruits are considered distinguishable, multiply by $4!\,7!$: $70 \cdot 24 \cdot 5040 = 8\,467\,200$.

### 11\*. No two even numbers adjacent

The set has 5 odd numbers $(1, 3, 5, 7, 9)$ and 3 even numbers $(2, 4, 6)$. Arrange the odd ones ($5!$), choose 3 of the 6 gaps for the even ones and order them ($\binom{6}{3} \cdot 3!$):

$$\binom{6}{3} \cdot 3! \cdot 5! = 20 \cdot 6 \cdot 120 = \mathbf{14\,400}.$$

This agrees with the teacher's answer.

### 12\*. Ten people around a circle

Seatings that differ only by a rotation are the same. Fix one person's chair to remove the rotation; the other 9 people can be arranged in $9!$ ways:

$$\frac{10!}{10} = 9! = \mathbf{362\,880}.$$

### 13. Seven points on a circle

No three points on a circle are collinear, so every choice of vertices gives a genuine (convex) polygon.

- **a)** $\binom{7}{3} = \mathbf{35}$ triangles.
- **b)** A polygon needs at least 3 vertices:

$$\sum_{k=3}^{7} \binom{7}{k} = 2^7 - \binom{7}{0} - \binom{7}{1} - \binom{7}{2} = 128 - 1 - 7 - 21 = \mathbf{99}.$$

### 14. Pairs of small squares without a common side

The cross consists of 8 small squares: a horizontal row of 5, two more above the middle square and one below it. All pairs: $\binom{8}{2} = 28$. Pairs sharing a side: the 4 neighbouring pairs in the row, the 2 pairs in the upper arm (middle with the one above, and those two upper squares together), and the middle with the one below: $4 + 2 + 1 = 7$.

Answer: $28 - 7 = \mathbf{21}$.

### 15\*. Three balls of different colours

Choose the 3 colours, $\binom{5}{3} = 10$, then one of the 4 numbered balls in each chosen colour, $4^3 = 64$:

$$\binom{5}{3} \cdot 4^3 = \mathbf{640}.$$

This agrees with the teacher's answer.

### 16. Shortest paths in the grid

The grid is 5 squares wide and 4 squares high. Put A $= (0,0)$, B $= (5,4)$, and C $= (3,2)$. A shortest path is a word of 5 R's (right) and 4 U's (up):

$$\#(A \to B) = \binom{9}{4} = \mathbf{126}.$$

Through C: a path $A \to C$ (3 R, 2 U) followed by a path $C \to B$ (2 R, 2 U):

$$\binom{5}{2} \cdot \binom{4}{2} = 10 \cdot 6 = \mathbf{60}.$$

### 17. MRĄGOWO

7 letters, with O appearing twice (Ą is a separate letter from A). All arrangements: $\dfrac{7!}{2!} = 2520$. With OO glued together: $6! = 720$.

Answer: $2520 - 720 = \mathbf{1800}$.

### 18. Chess tournament

Every pair of players plays once, so $\binom{n}{2} = \dfrac{n(n-1)}{2} = 120$, i.e. $n(n-1) = 240 = 16 \cdot 15$. Answer: $\mathbf{16}$ players.

### 19. Handshakes

$\binom{n}{2} = 66$, so $n(n-1) = 132 = 12 \cdot 11$. Answer: $\mathbf{12}$ people.

### 20. Apples and pears

$\binom{n}{2} \cdot \binom{6}{2} = 150$, and $\binom{6}{2} = 15$, so $\binom{n}{2} = 10$, i.e. $n(n-1) = 20$. Answer: $n = \mathbf{5}$ apples.

### 21.

$\binom{12}{7} = \mathbf{792}$.

### 22.

- **a)** All 5-person teams minus those containing both Alicja and Beata (then 3 more people from the other 10):

$$\binom{12}{5} - \binom{10}{3} = 792 - 120 = \mathbf{672}.$$

- **b)** Either both are in (3 more from 10) or neither is (5 from 10):

$$\binom{10}{3} + \binom{10}{5} = 120 + 252 = \mathbf{372}.$$

### 23. 7 women, 5 men

- **a)** $\binom{7}{2}\binom{5}{3} = 21 \cdot 10 = \mathbf{210}$.
- **b)** Complement (teams of women only): $\binom{12}{5} - \binom{7}{5} = 792 - 21 = \mathbf{771}$.
- **c)** No man, or exactly one man: $\binom{7}{5} + \binom{7}{4}\binom{5}{1} = 21 + 35 \cdot 5 = \mathbf{196}$.

### 25. The urn with 27 balls

Let $w$ be the number of white balls and $b = 27 - w$ the number of black ones.

- Any 13 balls contain a black one, so 13 white balls cannot be chosen: $w \leq 12$.
- Any 16 balls contain a white one, so 16 black balls cannot be chosen: $b \leq 15$, i.e. $w \geq 12$.

Hence $w = \mathbf{12}$ white balls (and 15 black ones).

### 25. (second) Triangles in the picture

The picture consists of 9 lines through the apex (the two sides and 7 inner lines) and 8 horizontal segments (7 inner ones and the base), each running from side to side.

Three lines form a triangle only if they are not concurrent and no two of them are parallel. Three apex lines all meet at the apex, and two horizontals are parallel. So every triangle consists of exactly two apex lines and one horizontal:

$$\binom{9}{2} \cdot 8 = 36 \cdot 8 = \mathbf{288}.$$

### Distributing chocolates

Stars and bars: the number of ways to distribute $n$ identical objects among $k$ distinguishable people is $\binom{n + k - 1}{k - 1}$.

- 20 identical chocolates, 3 children: $\binom{22}{2} = \mathbf{231}$.
- 20 identical chocolates, 4 children, exactly 5 each: only $\mathbf{1}$ way.
- 20 different chocolates, 4 children, exactly 5 each: an ordered partition into blocks of size 5:

$$\binom{20}{5}\binom{15}{5}\binom{10}{5}\binom{5}{5} = \frac{20!}{(5!)^4} = \mathbf{11\,732\,745\,024}.$$

- 20 identical chocolates, 4 children: $\binom{23}{3} = \mathbf{1771}$.
- 20 identical chocolates, 4 children, at least one each: first give every child one chocolate, then distribute the remaining 16 freely: $\binom{19}{3} = \mathbf{969}$.

## Partitions of a set and combinations with repetition

### 1. Pola's cookies

Combinations with repetition of 6 items from 3 kinds: $\binom{6 + 3 - 1}{3 - 1} = \binom{8}{2} = \mathbf{28}$.

### 2. $x_1 + x_2 + x_3 + x_4 + x_5 = 13$

- **a)** $\binom{13 + 4}{4} = \binom{17}{4} = \mathbf{2380}$.
- **b)** Every $x_i \geq 1$: substitute $y_i = x_i - 1 \geq 0$, then $\sum y_i = 8$: $\binom{12}{4} = \mathbf{495}$.
  - "One $x_i \geq 1$", read as one *fixed* variable, say $x_1 \geq 1$: the sum of the rest after substitution is 12, $\binom{16}{4} = \mathbf{1820}$.
  - Read as "at least one $x_i \geq 1$": this is every solution, since the sum 13 cannot come from all zeros, so $2380$.
- **c)** One fixed variable, say $x_1 \geq 5$: substitute $y_1 = x_1 - 5$, sum 8: $\binom{12}{4} = \mathbf{495}$.
  - Read as "at least one $x_i \geq 5$": inclusion-exclusion over which variables are $\geq 5$ (three of them would need $15 > 13$):

$$5\binom{12}{4} - \binom{5}{2}\binom{7}{4} = 5 \cdot 495 - 10 \cdot 35 = 2125.$$

- **d)** Three fixed variables, say $x_1, x_2, x_3 \geq 2$: subtract $3 \cdot 2 = 6$, the sum becomes 7: $\binom{11}{4} = \mathbf{330}$.
  - Read as "at least three of the five variables are $\geq 2$": with $N_t = \binom{17 - 2t}{4}$ the number of solutions where $t$ given variables are $\geq 2$, inclusion-exclusion gives

$$\binom{2}{2}\binom{5}{3}N_3 - \binom{3}{2}\binom{5}{4}N_4 + \binom{4}{2}\binom{5}{5}N_5 = 10 \cdot 330 - 3 \cdot 5 \cdot 126 + 6 \cdot 35 = 1620.$$

### 3. Twelve identical letters, four post boxes

- **(a)** $\binom{12 + 3}{3} = \binom{15}{3} = \mathbf{455}$.
- **(b)** First put 2 letters into each box (8 letters), then distribute the remaining 4 freely: $\binom{4 + 3}{3} = \binom{7}{3} = \mathbf{35}$.

### 4. Mixes of 10 sweets of 4 kinds

$\binom{10 + 3}{3} = \binom{13}{3} = \mathbf{286}$.

### 5. Fourteen objects in three boxes

We treat the 14 objects as identical (this is the stars and bars section, and the teacher's answers use this reading).

- **(a)** At most one box can hold 8 or more objects ($8 + 8 > 14$), so there is no double counting. Choose that box (3 ways), put 8 objects into it, and distribute the remaining 6 freely among the 3 boxes: $\binom{8}{2} = 28$. Total $3 \cdot 28 = \mathbf{84}$, as in the teacher's answer.
- **(b)** All distributions: $\binom{16}{2} = 120$. Remove those from (a): $120 - 84 = \mathbf{36}$, as in the teacher's answer.
- **(c)** Write the number as three digits $d_1 d_2 d_3$ (with leading zeros), $d_1 + d_2 + d_3 = 20$, $0 \leq d_i \leq 9$. Since two digits give at most 18, each digit is at least 2. Put $e_i = d_i - 2 \geq 0$: then $e_1 + e_2 + e_3 = 14$ with $e_i \leq 7$. This is exactly part (b): $\mathbf{36}$ numbers.

### 6. Six identical balls, six numbered boxes

$\binom{6 + 5}{5} = \binom{11}{5} = \mathbf{462}$.

### 7. Grześ's parcels

The note in exercise 8 says that here sequences such as $(2,5,5,5)$ and $(5,5,2,5)$ count as different, i.e. the 6 parcels are distinguishable (they go to different friends). Each parcel gets one of 4 kinds of toy:

$$4^6 = \mathbf{4096}.$$

(If only the *collection* of toys mattered, it would be a combination with repetition: $\binom{6 + 3}{3} = 84$.)

### 8. Four dice, unordered result

A result is a multiset of 4 values from $\{1, \ldots, 6\}$: $\binom{4 + 5}{5} = \binom{9}{4} = \mathbf{126}$.

### 9\*. Sequences of length 200 with exactly 100 zeros in 7 runs

The 100 non-zero symbols separate the runs of zeros.

1. Split the 100 zeros into 7 non-empty runs (a composition of 100 into 7 positive parts): $\binom{99}{6}$ ways.
2. The 100 non-zero symbols are split into 8 groups: before the first run, in the 6 gaps between runs, and after the last run. The 6 inner groups must be non-empty, the two outer ones may be empty. Taking one symbol for each inner gap first, we distribute $100 - 6 = 94$ symbols into 8 groups: $\binom{94 + 7}{7} = \binom{101}{7}$ ways.
3. (i) Binary: every non-zero symbol is a 1, so there is nothing more to choose:

$$\binom{99}{6}\binom{101}{7} = \mathbf{19\,272\,669\,782\,483\,779\,200} \approx 1.93 \cdot 10^{19}.$$

(ii) Ternary: each of the 100 non-zero positions is a 1 or a 2:

$$\binom{99}{6}\binom{101}{7} \cdot 2^{100} \approx 2.44 \cdot 10^{49}.$$

In general, length $L$, $Z$ zeros, $R$ runs, alphabet of size $q$: $\binom{Z-1}{R-1}\binom{L-Z+1}{R}(q-1)^{L-Z}$. (Checked by brute force for small cases such as $L = 12$, $Z = 6$, $R = 3$, $q = 2$, giving 350.)

## Partitions of sets

### 1. A $2n$-element set split into two halves

- **(a)** Ordered (first block, second block): choose the first block, $\binom{2n}{n} = \dfrac{(2n)!}{n!\,n!}$.
- **(b)** Unordered: every unordered partition was counted twice in (a), so $\dfrac{1}{2}\binom{2n}{n} = \dfrac{(2n)!}{2\,n!\,n!}$.

Both agree with the teacher.

### 2. Four committees of sizes 3, 3, 5, 4 from 15 people

$3 + 3 + 5 + 4 = 15$, so everybody is used, and the committees are distinguishable (different tasks):

$$\frac{15!}{3!\,3!\,5!\,4!} = \mathbf{12\,612\,600}.$$

This agrees with the teacher.

### 3. Sixteen teams in 8 pairs

Order the 16 teams ($16!$), pair up positions 1-2, 3-4, and so on. Each pair can be swapped ($2^8$) and the 8 pairs can be permuted ($8!$):

$$\frac{16!}{8!\,(2!)^8} = 15 \cdot 13 \cdot 11 \cdot 9 \cdot 7 \cdot 5 \cdot 3 \cdot 1 = \mathbf{2\,027\,025}.$$

**Note:** the sheet prints $\dfrac{15!}{8!\,(2!)^8}$, which is not even an integer ($\approx 126\,689.06$). The numerator should be $16!$. (Equivalently: team 1 chooses its partner in 15 ways, the lowest remaining team in 13 ways, etc., giving $15 \cdot 13 \cdots 1$.)

### 4. Nine flags

$$\frac{9!}{3!\,2!\,4!} = \mathbf{1260}.$$

### 22. Committees of 3, 4 and 5 from 15 people

- **(a)** Disjoint committees: $\binom{15}{3}\binom{12}{4}\binom{8}{5} = 455 \cdot 495 \cdot 56 = \mathbf{12\,612\,600}$, as in the teacher's answer. (Same number as exercise 2 above: the 3 people left over act as a fourth "committee".)
- **(b)** No restrictions, each committee chosen independently from all 15: $\binom{15}{3}\binom{15}{4}\binom{15}{5} = 455 \cdot 1365 \cdot 3003 = \mathbf{1\,865\,088\,225}$, as in the teacher's answer.

### 23. Committees of 10 with a subcommittee of 3

Choose the committee, then the subcommittee inside it:

$$\binom{20}{10}\binom{10}{3} = 184\,756 \cdot 120 = \mathbf{22\,170\,720}.$$

(Equivalently $\binom{20}{3}\binom{17}{7}$: first the subcommittee, then the other 7 members.)

### 24\*\*. Binary sequences of length $n$ with $k$ non-adjacent ones

Write the $n - k$ zeros in a row; they create $n - k + 1$ gaps. Each one goes into a different gap:

$$\binom{n - k + 1}{k}.$$

For exercise 10\* ($n = 11$, $k = 4$) this gives $\binom{8}{4} = 70$. (Brute-force check: $n = 10$, $k = 3$ gives $\binom{8}{3} = 56$.)

### 25\*\*. Seven-digit numbers with exactly three 1's and two 2's

The two remaining digits come from $\{0, 3, 4, 5, 6, 7, 8, 9\}$ (8 choices each). Following the hint, split by the first digit.

1. First digit is 1: the other 6 places hold two 1's, two 2's and two "other" digits: $\dfrac{6!}{2!\,2!\,2!} \cdot 8^2 = 90 \cdot 64 = 5760$.
2. First digit is 2: the other 6 places hold three 1's, one 2 and two others: $\dfrac{6!}{3!\,1!\,2!} \cdot 8^2 = 60 \cdot 64 = 3840$.
3. First digit is another non-zero digit (3 to 9, 7 choices): the other 6 places hold three 1's, two 2's and one other: $7 \cdot \dfrac{6!}{3!\,2!\,1!} \cdot 8 = 7 \cdot 60 \cdot 8 = 3360$.

Total: $5760 + 3840 + 3360 = \mathbf{12\,960}$.

## The pigeonhole principle

### 4. Eleven natural numbers

There are only 10 possible units digits $(0, \ldots, 9)$, the "boxes". 11 numbers in 10 boxes: some box has two numbers, which then have equal units digits. $\square$

### 6. Vera's socks (5 colours, 10 socks of each)

- **a)** 5 socks can all have different colours; the 6th repeats a colour: $\mathbf{6}$.
- **b)** She might draw all 10 socks of one colour; the 11th is surely different: $\mathbf{11}$.
- **c)** Worst case without two pairs of different colours: all 10 socks of one colour plus one sock of each of the other 4 colours, i.e. 14 socks. The 15th sock completes a pair in a second colour: $\mathbf{15}$.
- **d)** Two pairs (possibly of the same colour). With 7 socks we can still have only one pair: 3 socks of one colour (one pair plus a spare) and one sock of each of the other 4 colours. Any 8 socks contain two disjoint pairs: if some colour has 4 or more socks, that colour gives two pairs; otherwise at most 3 per colour, and with only one colour having 2 or 3 socks we would have at most $3 + 4 = 7$ socks. Answer: $\mathbf{8}$.

All four agree with the teacher's answers.

### 6. (second) 35 crates, 4 varieties

If every variety had at most 8 crates, there would be at most $4 \cdot 8 = 32 < 35$ crates. So **yes**, some variety has at least $\lceil 35/4 \rceil = 9$ crates.

### 7. 25 numbers from $\{1, \ldots, 150\}$

The set $A$ has $\binom{25}{2} = 300$ two-element subsets. The sum of two different elements of $\{1, \ldots, 150\}$ lies between $1 + 2 = 3$ and $149 + 150 = 299$, so there are only $297$ possible sums. Since $300 > 297$, two different 2-element subsets have the same sum. $\square$

(Remark: two different pairs with the same sum cannot share an element, because $a + b = a + c$ forces $b = c$; so the two pairs are even disjoint.)

### 8. Six numbers from $\{1, \ldots, 100\}$

**Yes.** There are 5 remainders modulo 5. Among 6 numbers two have the same remainder, and their difference is divisible by 5. $\square$

### 9. $n_1, n_2, n_3$ and divisibility by 3

Consider the three partial sums $s_1 = n_1$, $s_2 = n_1 + n_2$, $s_3 = n_1 + n_2 + n_3$.

- If one of them is divisible by 3, we are done (all three are on the list).
- Otherwise their remainders mod 3 lie in $\{1, 2\}$, two boxes for three numbers, so two of them are congruent mod 3. Their difference is divisible by 3, and the possible differences are $s_2 - s_1 = n_2$, $s_3 - s_2 = n_3$, $s_3 - s_1 = n_2 + n_3$, which are all on the list. $\square$

(This is exactly the hint of the pasted exercise 13: map $\{n_1, n_1 + n_2, n_1 + n_2 + n_3\}$ into $\mathbb{Z}_3$.)

### 10. Five integers from $\{1, \ldots, 2023\}$, difference divisible by 4

There are only 4 residue classes mod 4, so among any 5 integers two are congruent mod 4 and their difference is divisible by 4. This happens for every choice, so the probability is $\mathbf{1}$.

### 8.1. A graph with all degrees different

For $n \geq 2$: **no** (for $n = 1$ the single vertex trivially works). In a simple graph on $n$ vertices the degrees lie in $\{0, 1, \ldots, n - 1\}$, which has $n$ values. But 0 and $n - 1$ cannot both occur: a vertex of degree $n - 1$ is adjacent to all others, so nobody has degree 0. Hence at most $n - 1$ values are available for $n$ vertices, and two vertices share a degree.

### 8. 2024 people

Model the people as vertices of a simple graph, with an edge between two people who know each other (the relation is symmetric). The number of acquaintances is the degree. By 8.1 with $n = 2024$, two people have the same number of acquaintances. $\square$ This is the teacher's solution as well.

### 9\*. The party problem

Answer: $\mathbf{6}$ people (the Ramsey number $R(3,3) = 6$).

- 6 people suffice: take any person $P$. Of the other 5, by the pigeonhole principle at least 3 are acquaintances of $P$ or at least 3 are strangers to $P$; say 3 acquaintances $X, Y, Z$ (the other case is symmetric). If any two of $X, Y, Z$ know each other, they form with $P$ three mutual acquaintances. If not, $X, Y, Z$ are three mutual strangers.
- 5 people are not enough: seat 5 people around a table and let each know exactly their two neighbours. There are no 3 mutual acquaintances (a 5-cycle has no triangle) and no 3 mutual strangers (the "non-neighbour" relation is again a 5-cycle).

### 10. 82 crayons

**Yes**, and this does not depend on the exact number of colours (the sheet itself puts "9 colours?" in brackets with a question mark):

- If there are at least 10 colours, take one crayon of each of 10 colours: 10 crayons of all different colours.
- If there are at most 9 colours, then since $82 > 9 \cdot 9$, some colour has at least $\lceil 82/9 \rceil = 10$ crayons.

(With exactly 9 colours, only the first alternative "10 of the same colour" is possible, and it is guaranteed because $82 = 9 \cdot 9 + 1$.)

### 11. 30 crayons in 4 colours

Suppose not: at most 9 red, 7 green, 7 blue and 6 orange crayons. Then there would be at most $9 + 7 + 7 + 6 = 29 < 30$ crayons, a contradiction. $\square$

### 12. Socks again (7 colours, 4 of each)

Worst case: 3 socks of each of the 7 colours, i.e. 21 socks, without four of one colour. The next sock makes four of a colour. Answer: $\mathbf{22}$.

### 13. (pasted) $n_1, n_2, n_3$

The same as exercise 9 above.

### 13. $S = \{3, \ldots, 12\}$, a pair with sum 15

**Yes.** Split $S$ into the 5 pairs with sum 15:

$$\{3, 12\},\ \{4, 11\},\ \{5, 10\},\ \{6, 9\},\ \{7, 8\}.$$

6 chosen numbers in 5 pairs: two of them come from the same pair, and their sum is 15. (With 5 numbers it can fail, e.g. $\{3, 4, 5, 6, 7\}$.)

### 15. 40 students aged 17 to 34

There are $34 - 17 + 1 = 18$ possible ages. Since $\lceil 40/18 \rceil = 3$, some age is shared by at least 3 students. 4 is not guaranteed: for example 4 ages with 3 students and 14 ages with 2 students gives $12 + 28 = 40$ students and nobody shares an age with 3 others. Answer: $n = \mathbf{3}$.

### 16. and 12\*(a). $n$ integers, none divisible by $n$

The remainders mod $n$ of the $a_i$ lie in $\{1, 2, \ldots, n - 1\}$ (none is 0), i.e. $n - 1$ boxes for $n$ numbers. Two of them, $a_i$ and $a_k$ with $i \neq k$, have the same remainder, so $n \mid a_i - a_k$. $\square$

(The teacher's sketch in 12\*(a) says "choose $n - 1$ integers from each of the $n - 1$ classes"; it should be *one* integer from each class.)

### 12\*(b). A consecutive block with sum divisible by $n$

Let $s_k = x_1 + x_2 + \ldots + x_k$ for $k = 1, \ldots, n$.

- If some $s_k$ is divisible by $n$, the block $x_1, \ldots, x_k$ works.
- Otherwise the $n$ numbers $s_1, \ldots, s_n$ have remainders in $\{1, \ldots, n - 1\}$, so two of them are congruent: $s_j \equiv s_k \pmod n$ with $j < k$. Then

$$s_k - s_j = x_{j+1} + x_{j+2} + \ldots + x_k$$

is divisible by $n$, and this is a consecutive block. $\square$

(This is the teacher's proof. In the sheet the list of partial sums is written as $a_1,\ a_1 + a_2,\ \ldots$, mixing the names: it should read $x_1,\ x_1 + x_2,\ \ldots$, i.e. $a_1, a_2, \ldots, a_n$. Example from the sheet: $3, 4, 17, 7, 16$ has partial sums $3, 7, 24, 31, 47$ with remainders mod 5 equal to $3, 2, 4, 1, 2$; the repeated remainder 2 at $k = 2$ and $k = 5$ gives the block $17 + 7 + 16 = 40$.)

## Additional harder combinatorics exercises

**1. Four-digit numbers with no two odd digits adjacent.** Look at the pattern of odd (O) and even (E) positions with no "OO". Positions 2 to 4 offer 5 odd or 5 even digits; the first position offers 5 odd digits or 4 even non-zero digits. Patterns of length 4 without OO: starting with O there are 3 (OEOE, OEEO, OEEE), starting with E there are 5 (EOEO, EOEE, EEOE, EEEO, EEEE). Each pattern gives $5^3$ choices for positions 2 to 4, so

$$5^3\,(5 \cdot 3 + 4 \cdot 5) = 125 \cdot 35 = \mathbf{4375}.$$

**2.** The same as exercise 9\* of the stars and bars section: $\binom{99}{6}\binom{101}{7}$ binary sequences and $\binom{99}{6}\binom{101}{7}\,2^{100}$ ternary ones.

**3. Ten-digit numbers with digit sum 6.** The first digit is at least 1; put $d_1' = d_1 - 1$. Then $d_1' + d_2 + \ldots + d_{10} = 5$, and no digit can exceed 9, so stars and bars applies directly: $\binom{5 + 9}{9} = \binom{14}{9} = \mathbf{2002}$.

**4. Removing one or two elements gives 190 sets.** With $|A| = n$ there are $\binom{n}{1} + \binom{n}{2} = \binom{n+1}{2}$ such sets. $\dfrac{n(n+1)}{2} = 190$ gives $n(n+1) = 380 = 19 \cdot 20$, so $|A| = \mathbf{19}$.

**5. Nine-digit numbers where every three consecutive digits sum to 10.** From $d_i + d_{i+1} + d_{i+2} = d_{i+1} + d_{i+2} + d_{i+3}$ we get $d_{i+3} = d_i$, so the number is $abcabcabc$ with $a + b + c = 10$, $a \geq 1$, all digits at most 9. Solutions of $a + b + c = 10$ in digits $0$ to $9$: $\binom{12}{2} - 3 = 63$ (removing the three solutions with a 10). Remove those with $a = 0$: $b + c = 10$ with $b, c \leq 9$ gives 9 solutions. Answer: $63 - 9 = \mathbf{54}$.

**6. Five-digit strings (leading zero allowed) using exactly three different digits.** Choose the 3 digits, $\binom{10}{3} = 120$, then count the surjections from 5 positions onto these 3 digits: $3^5 - 3 \cdot 2^5 + 3 = 150$. Total $120 \cdot 150 = \mathbf{18\,000}$.

**7. Five-digit natural numbers using exactly three different digits.** By symmetry among the 10 digits, exactly $\frac{1}{10}$ of the strings from 6 begin with 0. So $18\,000 \cdot \frac{9}{10} = \mathbf{16\,200}$.

**8.** The same as exercise 25 (the urn): $\mathbf{12}$ white balls.

**9. Nine-digit even numbers with exactly three 5's and three 3's.** The other 3 digits come from $\{0, 1, 2, 4, 6, 7, 8, 9\}$ (8 choices). The last digit must be even, so it is one of these "other" digits from $\{0, 2, 4, 6, 8\}$: 5 choices. The remaining 8 places hold three 5's, three 3's and two others: $\dfrac{8!}{3!\,3!\,2!} \cdot 8^2 = 560 \cdot 64 = 35\,840$. That gives $5 \cdot 35\,840 = 179\,200$ strings. Subtract those starting with 0: then 7 middle places hold three 5's, three 3's and one other: $5 \cdot \dfrac{7!}{3!\,3!\,1!} \cdot 8 = 5 \cdot 140 \cdot 8 = 5600$. Answer: $179\,200 - 5600 = \mathbf{173\,600}$.

**10. Six-digit numbers without zero, with two 9's, one 6, digit sum 30.** The other three digits sum to $30 - 18 - 6 = 6$, so none of them is 9 or 6 (a 6 would force the other two to be 0). The possible multisets are $\{1, 1, 4\}$, $\{1, 2, 3\}$, $\{2, 2, 2\}$. Arrangements of all six digits:

$$\frac{6!}{2!\,2!} + \frac{6!}{2!} + \frac{6!}{2!\,3!} = 180 + 360 + 60 = \mathbf{600}.$$

**11. Each lowercase letter before its uppercase letter.** Swapping the two letters of one pair is a bijection between permutations, so the 16 possible "orientations" of the 4 pairs occur equally often, and exactly $\frac{1}{2^4}$ of all permutations have every pair in the right order: $\dfrac{8!}{2^4} = \dfrac{40\,320}{16} = \mathbf{2520}$.

**12. Six numbered balls into five numbered drawers, none empty.** Count surjections $\{1, \ldots, 6\} \to \{1, \ldots, 5\}$. One drawer gets two balls: choose those two balls, $\binom{6}{2} = 15$, then assign the 5 "groups" to the 5 drawers bijectively, $5! = 120$: $15 \cdot 120 = \mathbf{1800}$. (By inclusion-exclusion: $\sum_{j=0}^{5} (-1)^j \binom{5}{j}(5-j)^6 = 1800$.)
