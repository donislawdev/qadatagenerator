package guard

// What a guard is, and how we know it can fail.
//
// Split out of the register beside it on 2026-09-03, when that file reached the
// hard ceiling on the length of a file. The ceiling may only be lowered, so the
// answer is to divide rather than to raise it, and this is the seam that costs
// nothing: what a guard IS does not change when one is added, and the register
// changes every time it does.
//
// # What changed on 2026-09-05, and why the last sentence here had to go
//
// This file used to end by saying that the split left the register as the whole
// of one file, which the tools find by that path. Two entries later the ceiling
// was reached again and the register itself had to be cut, so that sentence
// stopped being true. The tools now recognise an entry by its shape and scan
// every source of this package, which is why a third file may be added here
// without telling anything about it. Nothing outside depends on a filename any
// more, and that is the point.

// ProofState is how we know a guard can go red.
type ProofState string

const (
	// ByMutation means the mutation list carries an entry that breaks the
	// protected behaviour, and the named test goes red when it runs. This is
	// the strongest of them.
	ByMutation ProofState = "mutation"
	// ByProbe means the test shows in itself that it can go red. It runs its
	// check on a fault planted inside the test and requires the check to
	// report it, or it asks the check for both of its answers. This is the
	// default, over product code as well. A mutation is kept for a check that
	// reads the real tree and could pass while reading nothing, and for one
	// that keeps a promise about the user's data, network, secrets or
	// permissions.
	ByProbe ProofState = "probe"
	// SeenRed means the protected behaviour was broken once, the test was
	// seen to go red, and the fault is not kept. The test runs as before.
	// What is lost is only being told if a later change made it unable to
	// fail. That is the trade for how a screen looks and answers, for the
	// wording of a message, for what a run costs when its result is the same,
	// and for a further case of a rule that already keeps a fault of its own,
	// because each kept fault is a line of code to rewrite when that code
	// moves. It is not for the only fault that guards the data the tool
	// writes, the damage, the manifest, a verdict, or a promise about the
	// user's files, network or permissions.
	SeenRed ProofState = "seen red"
	// Unproven means nobody has shown this one can fail. Said out loud so
	// that it does not read like the others. This list may only shrink.
	Unproven ProofState = "unproven"
)

// Guard is one protected behaviour together with the test that protects it.
type Guard struct {
	// Behaviour is what stops being true if this guard is removed. One
	// sentence, in the present tense, about the product rather than about the
	// test.
	Behaviour string
	// Test is the name of the function that goes red.
	Test string
	// Package is where that function lives, relative to the module root.
	Package string
	// Proof is how we know it can go red.
	Proof ProofState
}

// UnprovenCeiling is a ratchet. It may only be lowered.
//
// Raising it to make a run green is the same act as editing a golden value for
// the same reason. Lowering it is ordinary work.
//
// It stood at one until the window existed, and the reason was written here
// rather than left to be rediscovered: the rule that the command line binary
// never reaches the window could not be broken on purpose while there was no
// window to reach, so a mutation adding that import reported a broken tree
// instead of a caught fault. The condition for the return was stated as the
// day the graphical half exists, that day came with the theme package, and
// the mutation now compiles and is caught. This is what a condition for a
// return is for.
const UnprovenCeiling = 0

// CountByProof returns how many guards are in each state.
func CountByProof() map[ProofState]int {
	counts := make(map[ProofState]int, 4)
	for _, guard := range Guards {
		counts[guard.Proof]++
	}
	return counts
}
