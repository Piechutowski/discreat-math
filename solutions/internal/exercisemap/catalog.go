package exercisemap

type section uint8

const (
	sectionPropositional section = iota
	sectionPredicate
	sectionProof
	sectionRecurrence
	sectionCombinatorics
	sectionRelations
	sectionMock
	sectionCount
)

type origin uint8

const (
	originLecture origin = iota
	originMixed
	originOutside
)

type exercise struct {
	id      string
	name    string
	title   string
	lecture string
	needs   []string
	missing string
	section section
}

type entry struct {
	id      string
	name    string
	title   string
	lecture string
	needs   []string
	missing string
}

type stage struct {
	section section
	entries []entry
}

var stages = []stage{
	{section: sectionPropositional, entries: propositionalBase},
	{section: sectionPredicate, entries: predicate},
	{section: sectionProof, entries: proof},
	{section: sectionPropositional, entries: propositionalLate},
	{section: sectionRecurrence, entries: recurrence},
	{section: sectionRelations, entries: relationsEarly},
	{section: sectionCombinatorics, entries: combinatoricsBase},
	{section: sectionCombinatorics, entries: combinatoricsBuilt},
	{section: sectionRelations, entries: relationsLate},
	{section: sectionMock, entries: mockTest},
}

var mockTest = []entry{
	{"mock.v1q1", "V1 Q1", "Is the formula a tautology?", "01a p.17 to 21", []string{"prop.2"}, ""},
	{"mock.v1q2", "V1 Q2", "∃n∀m (n ≤ m) in ℕ and ℤ", "01b p.10 to 11", []string{"pred.10"}, ""},
	{"mock.v1q3", "V1 Q3", "Properties of ≤, its matrix", "04 p.3 to 5, p.8", []string{"rel.1"}, ""},
	{"mock.v1q4", "V1 Q4", "10 digits, exactly four 0s", "03 p.7, p.10", []string{"comb.p8"}, ""},
	{"mock.v1q5", "V1 Q5", "aₙ = 7aₙ₋₁ − 12aₙ₋₂", "02 p.13 to 14", []string{"rec.11"}, ""},
	{"mock.v2q1", "V2 Q1", "Permutations of KOMPUTER", "03 p.4", []string{"comb.p2abc"}, ""},
	{"mock.v2q2", "V2 Q2", "Terms of aₙ = 2aₙ₋₁ + aₙ₋₂", "02 p.2", []string{"rec.6"}, ""},
	{"mock.v2q3", "V2 Q3", "Students and doughnuts", "01b p.6 to 7", []string{"pred.1a"}, ""},
	{"mock.v2q4", "V2 Q4", "Euclidean R, universal on R[x]", "04 p.5 to 6", []string{"rel.1", "rel.2.1"}, ""},
	{"mock.v2q5", "V2 Q5", "Consistent set and entailment", "01a p.22, 01c p.1 to 3", []string{"prop.8"}, ""},
}

var propositionalBase = []entry{
	{"prop.1", "Ex 1", "Evaluate for one valuation", "01a p.16", nil, ""},
	{"prop.2", "Ex 2", "Truth tables, classify", "01a p.17 to 21", nil, ""},
	{"prop.3", "Ex 3", "Relations between formulas", "01a p.22", nil, ""},
	{"prop.5", "Ex 5", "Consistent sets", "01a p.22", nil, ""},
	{"prop.5.1", "Ex 5.1", "Consistency of sentences", "01a p.6, p.22", nil, ""},
	{"prop.6", "Ex 6", "Entailment, counterexamples", "01a p.22 to 23", nil, ""},
	{"prop.0", "Ex 0", "Formulas as sets of strings", "01a p.13 to 14", []string{"prop.1"}, ""},
	{"prop.4", "Ex 4", "Tautology claims, true or not", "01a p.20 to 22", []string{"prop.2", "prop.6"}, ""},
	{"prop.8", "Ex 8", "Inconsistent set, entailment", "01a p.22, 01c p.1 to 3", []string{"prop.5", "prop.6"}, ""},
	{"prop.9", "Ex 9", "Chain of stronger formulas", "01a p.22", []string{"prop.3"}, ""},
}

var predicate = []entry{
	{"pred.1a", "Ex 1 a to d", "Categorical sentences", "01b p.7", nil, ""},
	{"pred.1e", "Ex 1 e to k", "Causes and liking", "01b p.6 to 8", nil, ""},
	{"pred.1l", "Ex 1 l", "Function symbol: father", "01b p.4 to 5", nil, ""},
	{"pred.1m", "Ex 1 m, n", "Three argument predicate", "01b p.8", nil, ""},
	{"pred.2", "Ex 2", "Truth values in ℕ and ℝ", "01b p.10 to 11", nil, ""},
	{"pred.10", "Ex 10", "∀m∃n (m + n = 7) in ℕ, ℤ", "01b p.10 to 11", nil, ""},
	{"pred.11", "Ex 11", "∀n∃m (m + 1 = n) in ℕ, ℤ", "01b p.10 to 11", nil, ""},
	{"pred.12", "Ex 12", "(x² + 1)y = 1 in ℕ, ℚ, ℝ", "01b p.11", nil, ""},
	{"pred.3", "Ex 3", "Restricted quantifiers", "01b p.9 to 10", nil, ""},
	{"pred.1o", "Ex 1 o to s", "Counting doughnuts with =", "01b p.6 to 8", []string{"pred.1a", "pred.1l"}, ""},
	{"pred.4", "Ex 4", "Counterexamples to converses", "01b p.9", []string{"pred.2", "pred.1a"}, ""},
	{
		"pred.5", "Ex 5", "Language of arithmetic", "01b p.4 to 6", []string{"pred.1o", "pred.1l"},
		"Defining a property with a formula; only the class example printed in the sheet shows it",
	},
	{
		"pred.6", "Ex 6", "Language of set theory", "01b p.4 to 6", []string{"pred.5"},
		"The language of set theory with ∈ and = appears in no lecture",
	},
}

var proof = []entry{
	{"proof.1a", "1a", "Exercises from the notebook", "01c p.3 to 7", nil, ""},
	{"proof.1i", "1i", "Σ(2k − 1) = n²", "01c p.4", nil, ""},
	{"proof.1o", "1o", "Σ(8k − 5) = 4n² − n", "01c p.4", nil, ""},
	{"proof.1j", "1j", "Σ k·k! = (n + 1)! − 1", "01c p.4", nil, ""},
	{"proof.1d", "1d", "2²ⁿ − 1 divisible by 3", "01c p.6", nil, ""},
	{"proof.1c", "1c", "7ⁿ − 1 divisible by 6", "01c p.11", nil, ""},
	{"proof.1b", "1b", "n³ − n divisible by 3", "01c p.6, p.11", nil, ""},
	{"proof.1k", "1k", "2ⁿ > 2n", "01c p.12", nil, ""},
	{"proof.1l", "1l", "2ⁿ < n!", "01c p.6 to 7", nil, ""},
	{"proof.1l2", "1l second", "3ⁿ > 2n + 1", "01c p.6, p.12", nil, ""},
	{"proof.1n", "1n", "Hanoi needs 2ⁿ − 1 moves", "02 p.4, p.11", nil, ""},
	{"proof.2a", "2a", "C(n, 2) = n(n − 1)/2", "03 p.9", nil, ""},
	{"proof.2e", "2e", "Pascal's rule", "03 p.11", nil, ""},
	{"proof.2b", "2b", "Σ C(n, k) = 2ⁿ", "03 p.15 to 16", nil, ""},
	{"proof.2c", "2c", "3n + 2 even, so n even", "01c p.2 to 3", nil, ""},
	{"proof.1e", "1e", "3ⁿ + 7ⁿ by 10, odd n", "01c p.6, p.11", []string{"proof.1c", "proof.1d"}, ""},
	{"proof.1p", "1p", "Product of (1 − 1/k)", "01c p.4", []string{"proof.1i"}, ""},
	{"proof.1r", "1r", "Product of (1 − 1/k²)", "01c p.4", []string{"proof.1p"}, ""},
	{"proof.1f", "1f", "An n set has 2ⁿ subsets", "01c p.4, 03 p.15", []string{"proof.2b", "proof.1i"}, ""},
	{"proof.1g", "1g", "Coins of 2 and 5", "01c p.7", []string{"proof.1k"}, ""},
	{"proof.1h", "1h", "Counterfeit coin", "01c p.3 to 4", []string{"proof.1n"}, ""},
	{"proof.2d", "2d", "n² + 3n + 2 is not prime", "01c p.1 to 2", []string{"proof.1b", "proof.2c"}, ""},
	{
		"proof.2f", "2f", "A \\ B = A \\ (A ∩ B)", "01a p.22", []string{"prop.2", "prop.3"},
		"Set difference and complement are not defined in these lectures; see the 2025 lecture on sets",
	},
	{
		"proof.2g", "2g", "(A ∩ B) ∪ (A ∩ Bᶜ) = A", "01a p.22", []string{"proof.2f"},
		"Set difference and complement are not defined in these lectures; see the 2025 lecture on sets",
	},
	{
		"proof.2h", "2h", "De Morgan's laws for sets", "01a p.22", []string{"proof.2f"},
		"Set difference and complement are not defined in these lectures; see the 2025 lecture on sets",
	},
}

var propositionalLate = []entry{
	{"prop.7", "Ex 7", "αₙ₊₁ = αₙ → p", "01a p.17 to 20, 02 p.3", []string{"prop.2", "proof.1i"}, ""},
	{"prop.10", "Ex 10*", "Nested implications of p⁰, p¹", "01a p.17 to 20", []string{"prop.7"}, ""},
}

var recurrence = []entry{
	{"rec.6", "Question 6", "aₖ = aₖ₋₁ + k", "02 p.10 to 11", nil, ""},
	{"rec.7", "Ex 7", "sₖ = sₖ₋₁ + 2k", "02 p.10 to 11", nil, ""},
	{"rec.10", "Ex 10", "cₖ = 2cₖ₋₁ − 1", "02 p.11", nil, ""},
	{"rec.8", "Question 8", "aₖ = 3aₖ₋₁ + 2", "02 p.11", nil, ""},
	{"rec.8.1", "Question 8.1", "aₖ = 5aₖ₋₁ + 3", "02 p.11", nil, ""},
	{"rec.9", "Ex 9", "tₙ = tₙ₋₁ + 3ⁿ⁻¹", "02 p.10 to 11", nil, ""},
	{"rec.1", "Ex 1", "Algorithm doubles its work", "02 p.4, p.11", nil, ""},
	{"rec.3.1", "Ex 3.1", "Split a set into two", "02 p.11", nil, ""},
	{"rec.11", "Question 11", "bₖ = 7bₖ₋₁ − 10bₖ₋₂", "02 p.13 to 14", nil, ""},
	{"rec.13", "Ex 13", "aₖ = 2aₖ₋₁ + 3aₖ₋₂", "02 p.13 to 14", nil, ""},
	{"rec.12", "Ex 12", "Double root: 4bₖ₋₁ − 4bₖ₋₂", "02 p.14 to 15", nil, ""},
	{"rec.14", "Ex 14", "Staircase, 1 or 2 steps", "02 p.5 to 6", nil, ""},
	{"rec.16", "Ex 16", "Words without aa", "02 p.9", nil, ""},
	{"rec.18", "Ex 18", "Even number of a", "02 p.10", nil, ""},
	{"rec.4", "Ex 4", "Dominoes in a 2 × n box", "02 p.5 to 6, p.15", []string{"rec.14", "rec.11"}, ""},
	{"rec.5", "Ex 5", "Dominoes and 2 × 2 squares", "02 p.13 to 14", []string{"rec.4"}, ""},
	{"rec.17", "Ex 17", "Words without ab", "02 p.9", []string{"rec.16"}, ""},
	{"rec.19", "Ex 19*", "Words without 344", "02 p.9", []string{"rec.17"}, ""},
	{"rec.15", "15", "Number of subsequences", "02 p.5", []string{"rec.14", "rec.1"}, ""},
	{"rec.2.1", "Ex 2.1", "Edges of the Koch curve", "02 p.11", []string{"rec.1"}, ""},
	{"rec.2.2", "Ex 2.2", "Edges of a complete graph", "02 p.11", []string{"rec.6", "proof.1i"}, ""},
	{"rec.3.2", "Ex 3.2", "Split a set into three", "02 p.11", []string{"rec.3.1", "rec.9"}, ""},
}

var relationsEarly = []entry{
	{"rel.1", "Ex 1", "Properties of five relations", "04 p.3 to 5", nil, ""},
	{"rel.3", "Ex 3", "Empty and full relation", "04 p.4 to 5", nil, ""},
	{"rel.5", "Ex 5", "nm ≥ 0 on ℤ", "04 p.3 to 6", nil, ""},
	{"rel.6", "Ex 6", "A common parent", "04 p.6", nil, ""},
	{"rel.6.1", "Ex 6.1", "The same parents", "04 p.6 to 7", nil, ""},
	{"rel.2.1", "Ex 2.1", "Transitive closures", "04 p.6", nil, ""},
	{"rel.7", "Ex 7", "Relation E on five letters", "04 p.6 to 7", nil, ""},
	{"rel.8", "Ex 8", "Subsets of the same size", "04 p.6 to 7", nil, ""},
	{"rel.8.1", "Ex 8.1", "Same smallest element", "04 p.6 to 7", nil, ""},
	{"rel.4.1", "Ex 4.1", "Strings differ in one place", "04 p.3 to 7", nil, ""},
	{"rel.4.2", "Ex 4.2", "Same number of ones", "04 p.6 to 7", nil, ""},
	{"rel.4.3", "Ex 4.3", "Ones differ by a multiple of 3", "04 p.6 to 7", nil, ""},
	{"rel.4.4", "Ex 4.4", "Ones differ by a multiple of 2", "04 p.6 to 7", nil, ""},
	{"rel.12", "Ex 12", "3 divides m − n", "04 p.6 to 7", nil, ""},
	{"rel.12.1", "Ex 12.1", "5 divides m − n, small set", "04 p.6 to 7", nil, ""},
	{"rel.12.2", "Ex 12.2", "5 divides m − n on ℤ", "04 p.6 to 8", nil, ""},
	{"rel.4", "Ex 4", "Which properties imply others", "04 p.4 to 5", []string{"rel.1", "rel.3"}, ""},
	{"rel.12.3", "Ex 12.3", "5 divides m² − n²", "04 p.6 to 7", []string{"rel.12.2"}, ""},
	{"rel.11", "Ex 11", "k + n = l + m on ℕ²", "04 p.6 to 7", []string{"rel.8"}, ""},
	{"rel.14.1", "Ex 14.1", "Euclidean: serial on R⁺[x]", "04 p.5 to 6", []string{"rel.2.1", "rel.1", "proof.1i"}, ""},
	{"rel.14.2", "Ex 14.2", "Euclidean: universal on R⁺[x]", "04 p.5 to 6", []string{"rel.14.1"}, ""},
	{
		"rel.14", "Ex 14", "Relation induced by a language", "04 p.6 to 7", []string{"rel.4.1", "rel.4.2"},
		"Words over an alphabet, Σ* and the index of a relation appear in no lecture",
	},
}

var relationsLate = []entry{
	{"rel.13", "Ex 13*", "Count reflexive, symmetric", "04 p.3 to 4", []string{"rel.1", "comb.p1abc"}, ""},
	{"rel.10", "Ex 10", "Equivalence relations on 4", "04 p.8", []string{"rel.7", "comb.s1"}, ""},
}
