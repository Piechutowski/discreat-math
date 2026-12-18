# Exercises 5.1 to 10, explained

Notation: `1` means true, `0` means false. A valuation is one assignment of values to the variables, so one row of a truth table.

Two facts about implication are used again and again:

- If the right side of `A → B` is `1`, the whole implication is `1`.
- If the right side is `0`, then `A → 0` has the value of `~A`. A false right side flips the left side.

---

## Exercise 5.1

### Translate into formulas

| Variable | Meaning |
|---|---|
| `b` | the backup process completed successfully |
| `m` | the maintenance checks completed successfully |
| `s` | the database is in a safe state |

The set becomes

    { b → s,  m → s,  b ∨ m,  ~s }

### Check consistency

This is exactly set 3 from Exercise 5 with different letters.

- `~s` must be `1`, so `s = 0`.
- `b → s` with `s = 0` forces `b = 0`.
- `m → s` with `s = 0` forces `m = 0`.
- Then `b ∨ m = 0`, but it must be `1`.

No valuation makes all four sentences true.

**Answer: the set is inconsistent.** In plain words, if either process succeeded the database would be safe, and one of them did succeed, so the database cannot be unsafe.

---

## Exercise 7

The sequence is defined step by step:

    α0 = p
    α1 = α0 → p = p → p
    α2 = α1 → p = (p → p) → p
    α3 = α2 → p = ((p → p) → p) → p

### Compute the first few

- `α0 = p`. Not a tautology, it is `0` when `p = 0`.
- `α1 = p → p`. Always `1`, a tautology.
- `α2 = (p → p) → p`. The left side is always `1`, so this is `1 → p`, which equals `p`. Not a tautology.
- `α3 = α2 → p`, and `α2` behaves like `p`, so `α3` behaves like `p → p`. A tautology.

### The pattern

The values alternate:

- `n` even: `αn` is equivalent to `p`.
- `n` odd: `αn` is equivalent to `1` (a tautology).

### Why it continues forever (induction)

- If `αn` is equivalent to `p`, then `αn+1 = αn → p` is equivalent to `p → p`, which is a tautology.
- If `αn` is a tautology, then `αn+1 = 1 → p`, which is equivalent to `p`.

So each step switches between "equivalent to `p`" and "tautology".

**Answer: `αn` is a tautology exactly when `n` is odd.**

---

## Exercise 8

We know two things:

1. `{α1, ..., αn}` is consistent: some valuation makes all `αi` true.
2. `{α1, ..., αn, ~β}` is inconsistent: no valuation makes all `αi` true and `β` false at the same time.

### What fact 2 says

Every valuation that makes all `αi` true must make `β` true. That is the definition of entailment:

    {α1, ..., αn} ⊨ β

This is the link from Exercise 6: `Γ ⊨ φ` holds exactly when `Γ ∪ {~φ}` is inconsistent.

### Translate to the formula

`(α1 ∧ ... ∧ αn) → β` could be `0` only in a valuation where the left side is `1` and `β` is `0`. That means all `αi` true and `β` false, which fact 2 rules out. So it is `1` in every valuation.

**Answer: `(α1 ∧ α2 ∧ ... ∧ αn) → β` is a tautology.**

Fact 1 adds a little more: there is a valuation making all `αi` true, and in it `β` is also true. So `β` is satisfiable, and the implication is not true only because its left side is always false.

---

## Exercise 9

We want a chain where each formula implies the next one, but never the other way. So each formula must be strictly weaker than the one before it.

### Example

Use a new variable at each step:

    α1 = p1
    α2 = p1 ∨ p2
    α3 = p1 ∨ p2 ∨ p3
    ...
    αi = p1 ∨ p2 ∨ ... ∨ pi

### `αi → αi+1` is a tautology

`αi+1` is `αi ∨ pi+1`. If `αi` is `1`, then `αi ∨ pi+1` is `1` as well. Adding a disjunct can only make a formula easier to satisfy.

### `αi+1 → αi` is not a tautology

Counterexample: `pi+1 = 1` and every other variable `0`.

- `αi+1 = 1`, because `pi+1` is one of its disjuncts.
- `αi = 0`, because all of `p1, ..., pi` are `0`.
- So `αi+1 → αi = 1 → 0 = 0`.

**Answer: yes, such a sequence exists, for example `αi = p1 ∨ ... ∨ pi`.**

### Why we need infinitely many variables

With only `k` variables there are `2^k` rows in a truth table, so there are only finitely many formulas that differ in meaning. A chain where each formula is strictly weaker than the previous one never repeats a meaning, so it cannot be infinite. Every such sequence must therefore keep introducing new variables.

---

## Exercise 10*

Write `xj = p^ij`. So `xj` is `p` when `ij = 1`, and `~p` when `ij = 0`. The formula is

    (...((x1 → x2) → x3) → ...) → xn

It is built from left to right. Call `v1` the value of `x1`, and `vk` the value of everything up to `xk`, so `vk = vk−1 → xk`.

### How one step works

Using the two facts at the top:

- If `xk = 1`, then `vk = 1`. A true right side resets the value to `1`.
- If `xk = 0`, then `vk = ~vk−1`. A false right side flips the value.

### What the final value depends on

Look at the values of `x1, ..., xn` in one valuation, and count the `0`s at the very end, after the last `1`. Call that number `z`.

- After the last `1` the value is `1`. Each of the `z` final zeros flips it, so the result is `1` exactly when `z` is even.
- If every `xj` is `0`, then `v1 = 0`, and the remaining `n − 1` zeros flip it. The result is `1` exactly when `n` is even, which is again "`z` is even" with `z = n`.

**Rule: the formula is `1` in a valuation exactly when the number of `0`s at the end is even.**

### Both valuations of `p`

There is only one variable, so we check `p = 1` and `p = 0`.

- `p = 1`: each `xj` has value `ij`. The values are the sequence `(i1, ..., in)` itself.
- `p = 0`: each `xj` has value `1 − ij`. The values are the sequence with every bit flipped.

Let `t` be the length of the last block of equal symbols in `(i1, ..., in)`. For example, in `(1, 0, 1, 1)` the last block is `1, 1`, so `t = 2`.

- If the sequence ends in `1`: with `p = 1` there are no zeros at the end, so the value is `1`. With `p = 0` the final block of `1`s becomes `t` zeros, so the value is `1` exactly when `t` is even.
- If the sequence ends in `0`: with `p = 0` the end becomes `1`s, so the value is `1`. With `p = 1` there are `t` zeros at the end, so the value is `1` exactly when `t` is even.

**Answer: the formula is a tautology exactly when the last block of equal symbols in `(i1, ..., in)` has even length.**

### Checks

| Sequence | Formula | Last block | Tautology? |
|---|---|---|---|
| `(1)` | `p` | length 1 | no |
| `(1, 1)` | `p → p` | length 2 | yes |
| `(0, 1)` | `~p → p` | length 1 | no, it is equivalent to `p` |
| `(1, 0)` | `p → ~p` | length 1 | no, it is equivalent to `~p` |
| `(0, 0)` | `~p → ~p` | length 2 | yes |
| `(1, 0, 0)` | `(p → ~p) → ~p` | length 2 | yes |
| `(1, 1, 1)` | `(p → p) → p` | length 3 | no |

The case `n = 1` is never a tautology, since the formula is just `p` or `~p`.

Exercise 7 is a special case: `αn` is this formula with `n + 1` copies of `p`, so all `1`s. The last block has length `n + 1`, which is even exactly when `n` is odd. That matches the answer to Exercise 7.
