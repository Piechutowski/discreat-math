package exercisemap

import "github.com/Piechutowski/volt/assert"

const (
	tConnectives = "01_propositional_calculus/Connectives and the main connective"
	tTables      = "01_propositional_calculus/Truth tables"
	tValuation   = "01_propositional_calculus/Valuation and interpretation"
	tMethod      = "01_propositional_calculus/The truth table method"
	tSemantic    = "01_propositional_calculus/Semantic properties of formulas"
	tRelations   = "01_propositional_calculus/Logical relations between formulas"
	tLaws        = "01_propositional_calculus/Important laws"
	tEntailment  = "01_propositional_calculus/Consistency and logical entailment"

	tLanguage   = "02_predicate_calculus/The language of predicate calculus"
	tTranslate  = "02_predicate_calculus/Translation schemas"
	tModel      = "02_predicate_calculus/Interpretation and model"
	tDomains    = "02_predicate_calculus/Number domains"
	tQuantifier = "02_predicate_calculus/Logical laws of the quantifiers"
	tTheories   = "02_predicate_calculus/Languages of theories"

	tRecurrence = "03_recurrences/Recurrence relations"
	tRecursive  = "03_recurrences/Recursive thinking"
	tWords      = "03_recurrences/Counting words recursively"
	tSums       = "03_recurrences/Explicit form and useful sums"
	tIteration  = "03_recurrences/The iteration method"
	tCharacter  = "03_recurrences/The characteristic equation"

	tDirect     = "04_proof_methods/Direct proof"
	tDivisible  = "04_proof_methods/Parity, divisibility, prime numbers"
	tIndirect   = "04_proof_methods/Contraposition and contradiction"
	tInduction  = "04_proof_methods/Mathematical induction"
	tFactorial  = "04_proof_methods/Sums, products, factorial, binomial coefficient"
	tSetsEquals = "04_proof_methods/Equality of sets"

	tProduct      = "05_combinatorics/The product rule and the rule of sum"
	tVariations   = "05_combinatorics/Permutations and variations"
	tRepeated     = "05_combinatorics/Permutations with repetition"
	tCombinations = "05_combinatorics/Combinations and the Newton symbol"
	tNewton       = "05_combinatorics/Properties of the Newton symbol"
	tSummary      = "05_combinatorics/Summary of the formulas"
	tComplement   = "05_combinatorics/Counting by the complement"
	tInclusion    = "05_combinatorics/The inclusion-exclusion principle"
	tGaps         = "05_combinatorics/The gap method"
	tStars        = "05_combinatorics/Combinations with repetition"
	tPartitions   = "05_combinatorics/Partitions of a set"
	tPigeonhole   = "05_combinatorics/The pigeonhole principle"

	tBinary      = "06_relations/Binary relation"
	tShown       = "06_relations/Representations"
	tFive        = "06_relations/The five basic properties"
	tFurther     = "06_relations/Further properties"
	tBetween     = "06_relations/Relationships between the properties"
	tCounting    = "06_relations/Counting relations"
	tClosures    = "06_relations/Closures"
	tEquivalence = "06_relations/Equivalence relations and classes"
	tCongruence  = "06_relations/Congruence modulo n"
	tBlocks      = "06_relations/Partitions and equivalence relations"
	tInduced     = "06_relations/The relation induced by a language"
)

var theoryLinks = map[string][]string{
	"prop.0": {tTables, tConnectives}, "prop.1": {tTables, tValuation}, "prop.2": {tMethod, tSemantic, tTables},
	"prop.3": {tRelations, tMethod}, "prop.4": {tSemantic, tRelations}, "prop.5": {tEntailment, tMethod},
	"prop.5.1": {tEntailment, tConnectives}, "prop.6": {tEntailment, tSemantic}, "prop.7": {tMethod, tConnectives},
	"prop.8": {tEntailment, tSemantic}, "prop.9": {tRelations, tLaws}, "prop.10": {tMethod, tTables},

	"pred.1a": {tTranslate, tLanguage}, "pred.1e": {tTranslate, tLanguage}, "pred.1l": {tLanguage},
	"pred.1m": {tTranslate, tLanguage}, "pred.1o": {tTranslate}, "pred.2": {tModel, tDomains},
	"pred.3": {tTranslate, tModel}, "pred.4": {tQuantifier, tModel}, "pred.5": {tTheories, tTranslate},
	"pred.6": {tTheories, tTranslate}, "pred.10": {tModel, tDomains, tTranslate},
	"pred.11": {tModel, tDomains, tTranslate}, "pred.12": {tModel, tDomains},

	"proof.1a": {tInduction}, "proof.1b": {tInduction, tDivisible}, "proof.1c": {tInduction, tDivisible},
	"proof.1d": {tInduction, tDivisible}, "proof.1e": {tInduction, tDivisible}, "proof.1f": {tInduction, tFactorial},
	"proof.1g": {tInduction}, "proof.1h": {tInduction}, "proof.1i": {tInduction, tFactorial},
	"proof.1j": {tInduction, tFactorial}, "proof.1k": {tInduction}, "proof.1l": {tInduction, tFactorial},
	"proof.1l2": {tInduction}, "proof.1n": {tInduction, tRecursive}, "proof.1o": {tInduction, tFactorial},
	"proof.1p": {tInduction, tFactorial}, "proof.1r": {tInduction, tFactorial}, "proof.2a": {tFactorial, tDirect},
	"proof.2b": {tFactorial, tNewton}, "proof.2c": {tIndirect, tDivisible}, "proof.2d": {tDirect, tDivisible},
	"proof.2e": {tFactorial, tDirect}, "proof.2f": {tSetsEquals, tLaws}, "proof.2g": {tSetsEquals, tLaws},
	"proof.2h": {tSetsEquals, tLaws},

	"rec.1": {tRecurrence, tIteration, tInduction}, "rec.2.1": {tRecursive, tIteration},
	"rec.2.2": {tRecursive, tSums}, "rec.3.1": {tIteration, tSums}, "rec.3.2": {tRecursive, tIteration, tSums},
	"rec.4": {tRecursive, tCharacter}, "rec.5": {tRecursive, tCharacter}, "rec.6": {tIteration, tSums},
	"rec.7": {tIteration, tSums}, "rec.8": {tIteration, tSums}, "rec.8.1": {tIteration, tSums},
	"rec.9": {tIteration, tSums}, "rec.10": {tIteration}, "rec.11": {tCharacter}, "rec.12": {tCharacter},
	"rec.13": {tCharacter}, "rec.14": {tRecursive}, "rec.15": {tRecursive}, "rec.16": {tWords},
	"rec.17": {tWords}, "rec.18": {tWords}, "rec.19": {tWords},

	"rel.1": {tFive, tShown}, "rel.2.1": {tClosures}, "rel.3": {tFive, tBetween, tBinary},
	"rel.4": {tBetween, tFive}, "rel.4.1": {tEquivalence, tFive}, "rel.4.2": {tEquivalence},
	"rel.4.3": {tEquivalence, tCongruence}, "rel.4.4": {tEquivalence, tCongruence}, "rel.5": {tFive, tEquivalence},
	"rel.6": {tEquivalence, tFive}, "rel.6.1": {tEquivalence}, "rel.7": {tEquivalence}, "rel.8": {tEquivalence},
	"rel.8.1": {tEquivalence}, "rel.10": {tBlocks}, "rel.11": {tEquivalence}, "rel.12": {tCongruence},
	"rel.12.1": {tCongruence}, "rel.12.2": {tCongruence}, "rel.12.3": {tCongruence}, "rel.13": {tCounting, tShown},
	"rel.14": {tInduced}, "rel.14.1": {tFurther, tClosures}, "rel.14.2": {tFurther, tClosures},

	"mock.v1q1": {tMethod, tSemantic}, "mock.v1q2": {tModel, tDomains}, "mock.v1q3": {tFive, tShown},
	"mock.v1q4": {tCombinations, tProduct}, "mock.v1q5": {tCharacter}, "mock.v2q1": {tVariations},
	"mock.v2q2": {tRecurrence}, "mock.v2q3": {tTranslate}, "mock.v2q4": {tFurther, tBinary},
	"mock.v2q5": {tEntailment},
}

var theoryLinksCombinatorics = map[string][]string{
	"comb.p1abc": {tProduct, tSummary}, "comb.p1de": {tVariations, tSummary}, "comb.p1f": {tRepeated},
	"comb.p1g": {tCombinations}, "comb.p1hi": {tCombinations, tComplement}, "comb.p1j": {tInclusion},
	"comb.h1k": {tPigeonhole}, "comb.p1l": {tProduct, tRepeated}, "comb.p1l5": {tInclusion},
	"comb.p2abc": {tVariations}, "comb.p2d": {tGaps}, "comb.p2.1": {tRepeated, tComplement},
	"comb.p3": {tVariations}, "comb.p4": {tProduct, tComplement}, "comb.p5": {tVariations, tPigeonhole},
	"comb.p6": {tVariations}, "comb.p7": {tCombinations, tProduct}, "comb.p8": {tCombinations, tProduct},
	"comb.p9": {tCombinations}, "comb.p10": {tGaps}, "comb.p11": {tGaps}, "comb.p12": {tVariations},
	"comb.p13": {tCombinations}, "comb.p14": {tCombinations, tComplement}, "comb.p15": {tCombinations, tProduct},
	"comb.p16": {tCombinations}, "comb.p17": {tRepeated, tComplement}, "comb.p18": {tCombinations},
	"comb.p19": {tCombinations}, "comb.p20": {tCombinations}, "comb.p21": {tCombinations},
	"comb.p22": {tCombinations, tComplement}, "comb.p23": {tCombinations, tComplement}, "comb.p25u": {tPigeonhole},
	"comb.p25t": {tCombinations}, "comb.choc": {tStars, tPartitions}, "comb.choc1": {tStars},

	"comb.r1": {tStars}, "comb.r2": {tStars}, "comb.r3": {tStars}, "comb.r4": {tStars},
	"comb.r5": {tStars, tComplement}, "comb.r6": {tStars}, "comb.r7": {tStars}, "comb.r8": {tStars},
	"comb.r9": {tStars, tGaps}, "comb.s1": {tPartitions}, "comb.s2": {tPartitions}, "comb.s3": {tPartitions},
	"comb.s4": {tRepeated}, "comb.s22": {tPartitions, tCombinations}, "comb.s23": {tCombinations, tProduct},
	"comb.s24": {tGaps}, "comb.s25": {tCombinations, tProduct},

	"comb.h4": {tPigeonhole}, "comb.h6a": {tPigeonhole}, "comb.h6b": {tPigeonhole},
	"comb.h7": {tPigeonhole, tCombinations}, "comb.h8a": {tPigeonhole}, "comb.h8b": {tPigeonhole},
	"comb.h81": {tPigeonhole}, "comb.h9": {tPigeonhole, tCongruence},
	"comb.h9s": {tPigeonhole}, "comb.h10c": {tPigeonhole}, "comb.h10p": {tPigeonhole}, "comb.h11": {tPigeonhole},
	"comb.h12": {tPigeonhole}, "comb.h12s": {tPigeonhole}, "comb.h13a": {tPigeonhole, tCongruence},
	"comb.h13b": {tPigeonhole}, "comb.h15": {tPigeonhole}, "comb.h16": {tPigeonhole, tCongruence},

	"comb.a1": {tGaps}, "comb.a2": {tStars, tGaps}, "comb.a3": {tStars}, "comb.a4": {tCombinations},
	"comb.a5": {tProduct}, "comb.a6": {tInclusion, tCombinations}, "comb.a7": {tInclusion, tCombinations},
	"comb.a8": {tPigeonhole}, "comb.a9": {tRepeated, tProduct}, "comb.a10": {tStars, tRepeated},
	"comb.a11": {tRepeated}, "comb.a12": {tInclusion},
}

func theoryLinksAll() map[string][]string {
	merged := map[string][]string{}
	for id, keys := range theoryLinks {
		merged[id] = keys
	}
	for id, keys := range theoryLinksCombinatorics {
		_, twice := merged[id]
		assert.That(!twice, "an exercise has its theory listed once")
		merged[id] = keys
	}
	assert.That(len(merged) == len(theoryLinks)+len(theoryLinksCombinatorics), "the theory lists do not overlap")
	return merged
}
