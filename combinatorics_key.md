# Combinatorics key

Read a question, answer a few short tests, arrive at the formula. Every combinatorics question of the exercise set is sorted at the end of this file, with the path that solves it. The same tree is clickable in `exercise_map.html#solver`, where you type the numbers and get the result.

## What this is called

* The thing you describe is an **identification key**, the tool biologists use to name a plant by answering one question after another. Drawn as a picture it is a **decision tree**.
* A repeating kind of question, such as "a team from a group", is a **problem schema**. Learning to spot the schema before calculating is **schema-based instruction**.
* Your table is a corner of the **Twelvefold Way**, Rota's table of twelve ways to put objects into boxes.
* Your sum type and product type idea is the **symbolic method** of Flajolet and Sedgewick. They even call the counted things **combinatorial classes**.
* A program that does this is a **math word problem solver**. Turning the sentence into a formula is **semantic parsing**, and a solver built from hand written rules is an **expert system**.

## 1. Four operations

You found two of them. There are four, and every formula in your table is made from them.

| The question says | Operation | In types | Example |
| --- | --- | --- | --- |
| do this **or** that | add | sum type, a `Die` or a `Coin` | `6 + 2 = 8` |
| do this **and then** that | multiply | product type, a pair `(Die, Coin)` | `6 * 2 = 12` |
| **not**, at least one | subtract | a type with some values forbidden | `2^16 - 1 = 65535` |
| these **count as the same** | divide | a type with some values made equal | `10!/10 = 362880` |

Your table, rebuilt:

* `n^k` is multiplying by the same number `k` times.
* `n!/(n-k)!` is multiplying while the choices run out, `n`, then `n-1`, then `n-2`.
* `C(n, k)` is the line above divided by `k!`, because the order counts as the same.
* `n!/(n1! * ... * nm!)` is `n!` divided once for every group of identical items.
* `C(n+k-1, k)` is an ordinary `C` in disguise. Write the choice as a row of `k` stars and `n-1` bars, then choose the places of the stars.

**Watch the words "or" and "and".** They add and multiply only when they join two separate actions. When they join two properties of one object, they do something else.

| Words | Joins | What to do |
| --- | --- | --- |
| roll a die **or** flip a coin | two actions | add |
| numbers from 1 to 100 divisible by 3 **or** by 7 | two properties, 21 has both | add, then subtract the overlap, `33 + 14 - 4 = 43` |
| roll a die **and** flip a coin | two actions | multiply |
| numbers from 1 to 100 divisible by 3 **and** by 7 | two properties | one count with both, divisible by 21, so 4 |

## 2. The tree

```text
WHAT IS ASKED?
|
|-- "to be sure", "guarantee", "must there be", "show that two ..."
|       PIGEONHOLE, go to section 5
|
|-- a formula for every n, and a pattern is forbidden (words without "aa")
|       RECURRENCE, another chapter, see the end of section 6
|
|-- "what is the probability"
|       good results / all results, when all are equally likely, count both with this tree
|
|-- the number of ways is given, n is missing
|       build the formula with this tree, then SOLVE FOR N
|
`-- "how many", "in how many ways"
        |
        Say in one sentence what ONE finished result is.
        |
        |-- several different actions, one after another
        |       STEPS       a * b * c, use the tree again for each step
        |
        |-- everybody is put into some group, and the group sizes are given
        |       GROUPS      n!/(n1! * ... * nm!)
        |                   if a groups have the same size and no names, divide by a!
        |
        |-- people around a round table
        |       CIRCLE      (n-1)!
        |
        `-- k things picked from n
                |
                SWAP TEST: swap two different things in the result. Is it a new result?
                |
                |-- YES, it is a row (number, password, seats, first and second)
                |       |
                |       |-- the same thing can be used again
                |       |       ROW WITH REPEATS    n^k
                |       |-- each thing at most once
                |       |       ROW                 n!/(n-k)!, all of them n!
                |       `-- all are used, some look identical
                |               TWINS               n!/(n1! * ... * nm!)
                |
                `-- NO, only the content matters
                        |
                        |-- each thing at most once
                        |       TEAM                C(n, k)
                        `-- only the amount of each kind matters
                                BAG                 C(n+k-1, k)

THEN READ THE CONDITIONS, section 3.
```

### The same tree as balls in boxes

When the swap test feels strange, ask it this way. Put `k` objects into `n` different boxes. Your table is hidden in the first two columns.

| The objects are | at most one per box | no limit | no box empty |
| --- | --- | --- | --- |
| **different** (people, numbered balls) | ROW `n!/(n-k)!` | ROW WITH REPEATS `n^k` | `n^k`, then OVERLAP |
| **identical** (chocolates, letters) | TEAM `C(n, k)` | BAG `C(n+k-1, k)` | GIVE FIRST `C(k-1, n-1)` |

### What is n and what is k

* **ROW WITH REPEATS.** Find who must get exactly one answer. Their number is the exponent. Each of 6 balls gets one of 5 drawers, so `5^6` and not `6^5`.
* **BAG.** `k` is the number of identical objects, `n` is the number of kinds or of receivers. For 20 chocolates and 3 children, `k = 20`, `n = 3`, and the answer is `C(22, 20) = 231`, the same as `C(22, 2) = 231`.

## 3. Conditions

The shape gives the starting formula. The conditions change it. Start with the strictest one.

| Words in the question | Pattern | What to do | Example |
| --- | --- | --- | --- |
| a number (no zero first), even, first digit odd, greater than 5000 | FIXED PLACE | fill the strict place first, then the others | 5-digit numbers, `9 * 10^4 = 90000` |
| exactly `k` zeros, ones, steps up | EXACTLY | choose the places with `C(places, k)`, then fill the rest | 16 bits, 7 ones, `C(16, 7) = 11440` |
| at least one, some, not both, no more than `c` | TAKE AWAY | all minus the bad ones | team with at least 1 man, `C(12, 5) - C(7, 5) = 771` |
| at most 1, both or neither, several possible sizes | CASES | split into cases that cannot happen together, add | at most 1 man, `C(7, 5) + C(7, 4) * 5 = 196` |
| must stand together | GLUE | glue them into one item, multiply by the orders inside | KOM together in any order, `6! * 3! = 4320` |
| **two** things apart | TAKE AWAY + GLUE | all minus glued | K and O apart, `8! - 2 * 7! = 30240` |
| **three or more** things apart, no two adjacent | GAPS | arrange the others, put these into different gaps, `m` items make `m+1` gaps | 4 apples among 7 pears, `C(8, 4) = 70` |
| divisible by 3 or 7, plays this or that | OVERLAP | add, subtract the pairs, add the triple | `33 + 14 - 4 = 43` |
| every digit appears, no drawer empty, **different** objects | OVERLAP | all, minus one missing, plus two missing, and so on | `3^10 - 3 * 2^10 + 3 = 55980` |
| each gets at least `c`, **identical** objects | GIVE FIRST | hand out the minimum, then BAG with what is left | 20 chocolates, 4 children, one each, `C(19, 3) = 969` |
| decreasing digits, `a` before `A` | FORCED ORDER | the order is not a choice, so choose only the set, or divide by the orders | `C(10, 8) = 45` and `8!/2^4 = 2520` |
| 120 games were played, how many players | SOLVE FOR N | write the formula, set it equal, solve | `C(16, 2) = 120` |

Pairs that look alike:

| Looks the same | The difference | Patterns |
| --- | --- | --- |
| 20 chocolates to 4 children, 5 each | identical gives 1 way, different gives `20!/(5!)^4 = 11732745024` | BAG with nothing left to choose, GROUPS |
| four dice | "how many results" is a row, "how many sets of numbers" is a bag | ROW WITH REPEATS, BAG |
| at least one in every box | identical objects or different objects | GIVE FIRST, OVERLAP |
| no two ones adjacent | the number of ones is given, or it is not | GAPS, recurrence |
| halves of a set | the halves have names, or they do not | GROUPS, GROUPS divided by `2!` |
| committees of 3, 4 and 5 | nobody serves twice, or anybody can | GROUPS, STEPS of TEAMS |

## 4. Check the answer

* It cannot be larger than the count without conditions. For "at least one 1 in 16 bits", placing a 1 and filling the rest freely gives `16 * 2^15 = 524288`, but there are only `2^16 = 65536` strings. The mistake is counting a string once for every 1 it has.
* It must be a whole number. A fraction means a wrong division.
* Try a tiny version, with 2 or 3 objects, and list all results by hand.
* For a number, ask whether zero can stand first.

## 5. Pigeonhole

You do not count ways here. You name the **objects** and the **boxes**.

| The question | Pattern | What to do | Example |
| --- | --- | --- | --- |
| how many must I take to be sure | WORST CASE | the largest unlucky selection, plus 1 | 3 colours of socks, `3 + 1 = 4` |
| is there a group of at least ... | FULLEST BOX | some box has at least `ceil(objects/boxes)` | 35 crates, 4 varieties, `ceil(35/4) = 9` |
| show that two of them ... | CHOOSE BOXES | invent boxes so that sharing a box proves the claim, then show there are more objects than boxes | see below |
| at least 10 red, or 8 green, or ... | LIMITS | assume every limit fails, add the largest amounts, compare with the total | `9 + 7 + 7 + 6 = 29`, and `29 < 30` |

How to choose the boxes:

| The claim is about | Boxes |
| --- | --- |
| a difference divisible by `d` | the remainders `0` to `d-1` |
| a sum of neighbouring terms divisible by `n` | the remainders of the partial sums `x1`, `x1+x2`, `x1+x2+x3` |
| two numbers with the sum 15 | the pairs with that sum, `{3, 12}`, `{4, 11}` and so on |
| two pairs with equal sums | all possible sums |
| the same number of friends | the possible numbers of friends, where 0 and "everybody" exclude each other |

## 6. Every exercise, sorted

The names are the ones from `exercise_map.md`. Cover the last two columns and guess the pattern from the words.

Learn these first, because they appear most often in the 131 rows below: BAG 24, TEAM 21, ROW WITH REPEATS 20, TAKE AWAY 17, ROW 16, STEPS 15, GIVE FIRST 13.

### Permutations, variations, combinations

| Exercise | Part | Words that decide | Patterns | Calculation |
| --- | --- | --- | --- | --- |
| Perm 1a to c | a | 5-digit integers | FIXED PLACE, ROW WITH REPEATS | `9 * 10^4 = 90000` |
| Perm 1a to c | b | password from 16 symbols | ROW WITH REPEATS | `16^5 = 1048576` |
| Perm 1a to c | c | toss, then roll, then pick | STEPS | `2^10 * 6^10 * 52 = 3219702939648` |
| Perm 1d, e | d | 10 people, 10 chairs in a row | ROW | `10! = 3628800` |
| Perm 1d, e | e | 10 people, 4 chairs | ROW | `10!/6! = 5040` |
| Perm 1f |  | letters of MISSISSIPPI | TWINS | `11!/(4! * 4! * 2!) = 34650` |
| Perm 1g |  | exactly 7 ones | EXACTLY | `C(16, 7) = 11440` |
| Perm 1h, i | h | at most 3 ones | CASES, EXACTLY | `C(16, 0) + C(16, 1) + C(16, 2) + C(16, 3) = 697` |
| Perm 1h, i | i | at least 1 one | TAKE AWAY, ROW WITH REPEATS | `2^16 - 1 = 65535` |
| Perm 1j |  | divisible by 3 or by 7 | OVERLAP | `33 + 14 - 4 = 43` |
| Perm 1k |  | to be sure of a matching pair | WORST CASE | `3 + 1 = 4` |
| Perm 1l i to iv | i | all sequences of 0, 1, 2 | ROW WITH REPEATS | `3^10 = 59049` |
| Perm 1l i to iv | ii | exactly 3 zeros and 7 ones | EXACTLY | `C(10, 3) = 120` |
| Perm 1l i to iv | iii | exactly 3 zeros, 4 ones, 3 twos | TWINS | `10!/(3! * 4! * 3!) = 4200` |
| Perm 1l i to iv | iv | exactly 3 zeros, the rest free | EXACTLY, ROW WITH REPEATS | `C(10, 3) * 2^7 = 15360` |
| Perm 1l v* |  | at least one of each digit | OVERLAP, ROW WITH REPEATS | `3^10 - 3 * 2^10 + 3 = 55980` |
| Perm 2a to c | a | next to each other in this order | GLUE, ROW | `6! = 720` |
| Perm 2a to c | b | next to each other in any order | GLUE, ROW | `6! * 3! = 4320` |
| Perm 2a to c | c | K and O not next to each other | TAKE AWAY, GLUE, ROW | `8! - 2 * 7! = 30240` |
| Perm 2d |  | no two of K, O, M adjacent | GAPS, ROW | `5! * 6 * 5 * 4 = 14400` |
| Perm 2.1 |  | WIELKOPOLSKA, the letters O apart | TAKE AWAY, GLUE, TWINS | `12!/(2! * 2! * 2!) - 11!/(2! * 2!) = 49896000` |
| Perm 3 |  | two people take seats | ROW | `20 * 19 = 380` |
| Perm 4 | a | four-digit, only digits 3 to 7 | ROW WITH REPEATS | `5^4 = 625` |
| Perm 4 | b | some repeated digits | TAKE AWAY, ROW WITH REPEATS, ROW | `5^4 - 5 * 4 * 3 * 2 = 505` |
| Perm 4 | c | even | FIXED PLACE, ROW WITH REPEATS | `2 * 5^3 = 250` |
| Perm 4 | d | greater than 5000 | FIXED PLACE, ROW WITH REPEATS | `3 * 5^3 = 375` |
| Perm 5 | a | injective, 8 arguments, 3 values | ROW | 0, there are too few values |
| Perm 5 | b | injective, 3 arguments, 8 values | ROW | `8 * 7 * 6 = 336` |
| Perm 5 | c | all functions | ROW WITH REPEATS | `8^3 = 512` |
| Perm 6 |  | ticket from one station to another | ROW | `25 * 24 = 600` |
| Perm 7 |  | the digit 1 exactly three times | EXACTLY, ROW WITH REPEATS | `C(10, 3) * 2^7 = 15360` |
| Perm 8 |  | first digit odd, exactly three zeros | FIXED PLACE, EXACTLY, ROW WITH REPEATS | `5 * C(7, 3) * 9^4 = 1148175` |
| Perm 9 |  | digits form a decreasing sequence | FORCED ORDER, TEAM | `C(10, 8) = 45` |
| Perm 10* |  | no apple next to another apple | GAPS | `C(8, 4) = 70` |
| Perm 11* |  | no two even numbers adjacent | GAPS, ROW | `C(6, 3) * 3! * 5! = 14400` |
| Perm 12* |  | chairs in a circle | CIRCLE | `10!/10 = 362880` |
| Perm 13 | a | triangles on 7 points | TEAM | `C(7, 3) = 35` |
| Perm 13 | b | polygons in total | TAKE AWAY, TEAM | `2^7 - 1 - 7 - 21 = 99` |
| Perm 14 |  | pairs that do not share a side | TAKE AWAY, TEAM | `C(9, 2) - 8 = 28` |
| Perm 15* |  | 3 balls, each of a different colour | STEPS, TEAM, ROW WITH REPEATS | `C(5, 3) * 4^3 = 640` |
| Perm 16 | all | shortest paths, right and up | EXACTLY | `C(9, 4) = 126` |
| Perm 16 | through C | pass through a point | STEPS, EXACTLY | `C(5, 2) * C(4, 2) = 60` |
| Perm 17 |  | MRĄGOWO, the letters O apart | TAKE AWAY, GLUE, TWINS | `7!/2! - 6! = 1800` |
| Perm 18 |  | 120 games, how many players | SOLVE FOR N, TEAM | `C(16, 2) = 120` |
| Perm 19 |  | 66 handshakes, how many people | SOLVE FOR N, TEAM | `C(12, 2) = 66` |
| Perm 20 |  | two apples with two pears, 150 ways | SOLVE FOR N, STEPS, TEAM | `C(5, 2) * C(6, 2) = 150` |
| Perm 21 |  | teams of 7 from 12 | TEAM | `C(12, 7) = 792` |
| Perm 22 | a | two people refuse to be together | TAKE AWAY, TEAM | `C(12, 5) - C(10, 3) = 672` |
| Perm 22 | b | both of them or neither | CASES, TEAM | `C(10, 3) + C(10, 5) = 372` |
| Perm 23 | a | 2 women and 3 men | STEPS, TEAM | `C(7, 2) * C(5, 3) = 210` |
| Perm 23 | b | at least 1 man | TAKE AWAY, TEAM | `C(12, 5) - C(7, 5) = 771` |
| Perm 23 | c | at most 1 man | CASES, STEPS, TEAM | `C(7, 5) + C(7, 4) * C(5, 1) = 196` |
| Perm 25 urn |  | among any 13 at least one black | LIMITS | `12 + 15 = 27`, so 12 white |
| Perm 25 triangles |  | two rays and one horizontal line | STEPS, TEAM | `C(9, 2) * 8 = 288` |
| Chocolates | 1 | identical, three children | BAG | `C(22, 2) = 231` |
| Chocolates | 2 | identical, exactly 5 each | BAG | 1, nothing is left to choose |
| Chocolates | 3 | different, exactly 5 each | GROUPS | `20!/(5!)^4 = 11732745024` |
| Chocolates | 4 | identical, four children | BAG | `C(23, 3) = 1771` |
| Chocolates, one each |  | identical, at least one each | GIVE FIRST, BAG | `C(19, 3) = 969` |

### Combinations with repetition

| Exercise | Part | Words that decide | Patterns | Calculation |
| --- | --- | --- | --- | --- |
| Rep 1 |  | six cookies of three kinds | BAG | `C(8, 2) = 28` |
| Rep 2 | a | equation, every variable at least 0 | BAG | `C(17, 4) = 2380` |
| Rep 2 | b | every variable at least 1 | GIVE FIRST, BAG | `C(12, 4) = 495` |
| Rep 2 | b | one fixed variable at least 1 | GIVE FIRST, BAG | `C(16, 4) = 1820` |
| Rep 2 | c | one fixed variable at least 5 | GIVE FIRST, BAG | `C(12, 4) = 495` |
| Rep 2 | d | three fixed variables at least 2 | GIVE FIRST, BAG | `C(11, 4) = 330` |
| Rep 3 | a | identical letters, four post boxes | BAG | `C(15, 3) = 455` |
| Rep 3 | b | at least two letters in each | GIVE FIRST, BAG | `C(7, 3) = 35` |
| Rep 4 |  | mixes of 10 sweets of 4 kinds | BAG | `C(13, 3) = 286` |
| Rep 5 | a | one of the boxes has at least 8 | STEPS, GIVE FIRST, BAG | `3 * C(8, 2) = 84` |
| Rep 5 | b | no box has more than 7 | TAKE AWAY, BAG | `C(16, 2) - 3 * C(8, 2) = 36` |
| Rep 5 | c | three digits with the sum 20 | GIVE FIRST, TAKE AWAY, BAG | `C(16, 2) - 3 * C(8, 2) = 36` |
| Rep 6 |  | identical balls, numbered boxes | BAG | `C(11, 5) = 462` |
| Rep 7 |  | 6 parcels, 4 kinds of toys | BAG | `C(9, 3) = 84` |
| Rep 8 |  | sets of numbers on four dice | BAG | `C(9, 4) = 126` |
| Rep 9* | i | binary, 100 zeros in 7 runs | STEPS, GIVE FIRST, BAG | `C(99, 6) * C(101, 7)` |
| Rep 9* | ii | ternary, the rest is 1 or 2 | STEPS, GIVE FIRST, BAG, ROW WITH REPEATS | `C(99, 6) * C(101, 7) * 2^100` |

### Partitions of sets

| Exercise | Part | Words that decide | Patterns | Calculation |
| --- | --- | --- | --- | --- |
| Part 1 | a | ordered partition into halves | GROUPS | `C(2n, n)` |
| Part 1 | b | unordered partition into halves | GROUPS | `C(2n, n)/2` |
| Part 2 |  | four committees for different matters | GROUPS | `15!/(3! * 3! * 5! * 4!) = 12612600` |
| Part 3 |  | 16 teams into 8 pairs, no names | GROUPS | `16!/(8! * 2^8) = 2027025` |
| Part 4 |  | flags, 3 white, 2 red, 4 blue | TWINS | `9!/(3! * 2! * 4!) = 1260` |
| Part 22 | a | nobody on more than one committee | GROUPS | `C(15, 3) * C(12, 4) * C(8, 5) = 12612600` |
| Part 22 | b | no restrictions | STEPS, TEAM | `C(15, 3) * C(15, 4) * C(15, 5) = 1865088225` |
| Part 23 |  | committee, then its subcommittee | STEPS, TEAM | `C(20, 10) * C(10, 3) = 22170720` |
| Part 24** |  | exactly k ones, no two adjacent | GAPS | `C(n-k+1, k)` |
| Part 25** |  | seven-digit number, three 1s, two 2s | EXACTLY, TAKE AWAY, ROW WITH REPEATS | `C(7, 3) * C(4, 2) * 8^2 - C(6, 3) * C(3, 2) * 8 = 12960` |

### Pigeonhole principle

| Exercise | Part | Words that decide | Patterns | Calculation |
| --- | --- | --- | --- | --- |
| PH 4 |  | two of 11 numbers, equal units digits | CHOOSE BOXES | `11 > 10`, boxes are the digits |
| PH 6 socks | a | guaranteed one pair | WORST CASE | `5 + 1 = 6` |
| PH 6 socks | b | guaranteed two colours | WORST CASE | `10 + 1 = 11` |
| PH 6 socks | c | two pairs of different colours | WORST CASE | `10 + 4 + 1 = 15` |
| PH 6 socks | d | two pairs of any colours | WORST CASE | `3 + 4 + 1 = 8` |
| PH 6 crates |  | is there a set of nine crates | FULLEST BOX | `ceil(35/4) = 9` |
| PH 7 |  | two pairs with the same sum | CHOOSE BOXES | `C(25, 2) = 300`, `300 > 297`, boxes are the sums 3 to 299 |
| PH 8 difference |  | a difference divisible by 5 | CHOOSE BOXES | `6 > 5`, boxes are the remainders |
| PH 9 |  | a sum of neighbours divisible by 3 | CHOOSE BOXES | `3 > 2`, boxes are the nonzero remainders of partial sums |
| PH 10 probability |  | a difference divisible by 4 | CHOOSE BOXES | `5 > 4`, so the probability is 1 |
| PH 8.1 |  | every vertex has a different degree | CHOOSE BOXES | `n > n-1`, degrees 0 and n-1 exclude each other |
| PH 8 people |  | the same number of acquaintances | CHOOSE BOXES | `2024 > 2023`, the same reason |
| PH 9* |  | 3 who all know or all do not know each other | FULLEST BOX | `ceil(5/2) = 3`, so 6 people |
| PH 10 crayons |  | 10 of one colour or 10 different | CASES, FULLEST BOX | `ceil(82/9) = 10` |
| PH 11 |  | 10 red, or 8 green, or 8 blue, or 7 orange | LIMITS | `9 + 7 + 7 + 6 = 29`, `29 < 30` |
| PH 12 |  | to be sure of four of one colour | WORST CASE | `7 * 3 + 1 = 22` |
| PH 13 mod 3 |  | a sum of neighbours divisible by 3 | CHOOSE BOXES | `3 > 2`, the same as PH 9 |
| PH 13 sum 15 |  | a pair whose sum is 15 | CHOOSE BOXES | `6 > 5`, boxes are the pairs with the sum 15 |
| PH 15 |  | at least n students of the same age | FULLEST BOX | `ceil(40/18) = 3` |
| PH 16 |  | a difference divisible by n | CHOOSE BOXES | `n > n-1`, boxes are the nonzero remainders |
| PH 12* |  | a block with a sum divisible by n | CHOOSE BOXES | `n > n-1`, boxes are the nonzero remainders of partial sums |

### Additional exercises

| Exercise | Part | Words that decide | Patterns | Calculation |
| --- | --- | --- | --- | --- |
| Add 1 |  | no two odd digits adjacent, amount unknown | CASES, FIXED PLACE, ROW WITH REPEATS | `5 * 4 * 5^3 + 3 * 5^4 = 4375` |
| Add 2 |  | the same as Rep 9* | STEPS, GIVE FIRST, BAG | `C(99, 6) * C(101, 7)` |
| Add 3 |  | 10-digit number, digit sum 6 | GIVE FIRST, BAG | `C(14, 9) = 2002` |
| Add 4 |  | remove one or two, 190 sets | SOLVE FOR N, CASES, TEAM | `19 + C(19, 2) = 190` |
| Add 5 |  | every three neighbours have the sum 10 | GIVE FIRST, TAKE AWAY, BAG | `C(11, 2) - 1 = 54` |
| Add 6 |  | string made of three different digits | STEPS, TEAM, OVERLAP | `C(10, 3) * (3^5 - 3 * 2^5 + 3) = 18000` |
| Add 7 |  | the same, but a number | TAKE AWAY, TEAM, OVERLAP | `18000 - 1800 = 16200` |
| Add 8 |  | the same as Perm 25 urn | LIMITS | `12 + 15 = 27`, so 12 white |
| Add 9 |  | even number, three 5s, three 3s | FIXED PLACE, EXACTLY, TAKE AWAY | `C(8, 3) * C(5, 3) * 8^2 * 5 - C(7, 3) * C(4, 3) * 8 * 5 = 173600` |
| Add 10 |  | two 9s, one 6, digit sum 30 | CASES, TWINS | `6!/(2! * 2!) + 6!/2! + 6!/(2! * 3!) = 600` |
| Add 11 |  | lowercase before its uppercase | FORCED ORDER, ROW | `8!/2^4 = 2520` |
| Add 12 |  | numbered balls, no drawer empty | OVERLAP, ROW WITH REPEATS | `5^6 - 5 * 4^6 + 10 * 3^6 - 10 * 2^6 + 5 = 1800` |

### Mock test

| Exercise | Part | Words that decide | Patterns | Calculation |
| --- | --- | --- | --- | --- |
| V1 Q4 |  | 10-digit number, exactly four zeros | FIXED PLACE, EXACTLY, ROW WITH REPEATS | `C(9, 4) * 9^6 = 66961566` |
| V2 Q1 |  | permutations of KOMPUTER | ROW | `8! = 40320` |

### The 2025 sheets

| Exercise | Part | Words that decide | Patterns | Calculation |
| --- | --- | --- | --- | --- |
| Sheet 3, Ex 3 | a | 3 tickets, 8 seats | ROW | `8 * 7 * 6 = 336` |
| Sheet 3, Ex 3 | b | 8-digit numbers from 4 digits | ROW WITH REPEATS | `4^8 = 65536` |
| Sheet 3, Ex 3 | c | 20 people, 20 seats | ROW | `20!` |
| Sheet 3, Ex 3 | d | 3 yellow, 4 white, 3 black balls | TWINS | `10!/(3! * 4! * 3!) = 4200` |
| Sheet 3, Ex 3 | e | 2 women and 3 men | STEPS, TEAM | `C(4, 2) * C(6, 3) = 120` |
| Sheet 4, Ex 1 |  | not divisible by 2 or 3 or 5 | TAKE AWAY, OVERLAP | `100 - (50 + 33 + 20 - 16 - 10 - 6 + 3) = 26` |
| Sheet 4, Ex 2 | a | at least one of the games | OVERLAP | `4 + 5 - 2 = 7` |
| Sheet 4, Ex 2 | b | no game at all | TAKE AWAY, OVERLAP | `30 - (4 + 5 - 2) = 23` |
| Sheet 4, Ex 3 |  | to be certain of a pair, 5 colours | WORST CASE | `5 + 1 = 6` |

### Counting questions in other chapters

These say "how many" too, but most of them leave this tree.

| Exercise | Words that decide | Where it goes |
| --- | --- | --- |
| Recurrences Ex 16, 17, 19 | words of length n without `aa`, `ab`, `344` | recurrence on the last letter, because the number of forbidden letters is not given |
| Recurrences Ex 18 | an even number of the letter a | recurrence on the last letter |
| Recurrences Ex 14, 4, 5 | staircase, dominoes | recurrence on the last step or tile |
| Recurrences Ex 3.1, 3.2 | split a set into two or three non-empty sets | recurrence on the last element, because the sizes are not given |
| Recurrences 15 | all subsequences | ROW WITH REPEATS, each term is in or out, `2^n` |
| Recurrences Ex 2.2 | edges of a complete graph | TEAM, `C(n, 2)`, but a recurrence is asked for |
| Relations Ex 13* | how many symmetric relations on n elements | STEPS, one choice for every free cell of the matrix |

## 7. One question, start to end

**How many 10-digit numbers contain exactly four zeros?** (mock test, version 1, question 4)

1. **What is asked?** How many, so I count.
2. **One finished result?** A row of ten digits. Swapping two different digits gives a new number, and digits can repeat, so ROW WITH REPEATS.
3. **Conditions?** A number, so FIXED PLACE, no zero first. Exactly four zeros, so EXACTLY.
4. **Strictest first.** The zeros have only 9 allowed places, `C(9, 4) = 126`.
5. **The rest.** Six places, each with 9 nonzero digits, `9^6 = 531441`.
6. **Join.** Choose the places **and then** fill the rest, so multiply, `126 * 531441 = 66961566`.
7. **Check.** Smaller than all 10-digit numbers, `9 * 10^9 = 9000000000`. Zero cannot stand first.
