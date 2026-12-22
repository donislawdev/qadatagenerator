package guard

// The part of the register about what a release carries beside the binaries:
// the notices of other people's work today, and the pieces of the release
// pipeline that B-419 adds after them.
//
// It is a part of its own because the release pipeline is one subject. Every
// tool that reads the register reads every proof*.go of this package.
var releaseGuards = []Guard{
	// --- the notices of other people's work (DEC-327) -----------------------
	//
	// Probes, not mutations. The guard reads the real build through go list
	// and is loud when the gathering reaches nothing: it stops when the walk
	// never arrives at the licence of the Go distribution, and it fails on an
	// exception no walk reached or a landmark of the window's roads it lost.
	// Its checks are proved by a canary that plants one gap per question. On
	// 2026-11-18 a version and a notice taken out of the command line's file,
	// and four faults put into the window's, were each caught once by hand.
	{"every module, licence file and copyright statement each binary links stands in its notices", "TestTheNoticesCoverWhatTheBinaryLinks", "internal/guard", ByProbe},
	{"the notices check sees a missing module, a wrong version, a missing text and a section for nothing", "TestTheNoticesGuardCanFail", "internal/guard", ByProbe},
	{"an #include is followed to where the compiler finds the file, and no further", "TestAnIncludeIsFollowedTheWayTheCompilerLooks", "internal/guard", ByProbe},
	{"a copyright statement in a source comment is read off it, and a sentence about copyright is not", "TestACopyrightStatementIsReadOffAComment", "internal/guard", ByProbe},

	// The code the C compiler links into the window of its own, which no walk
	// of go list reaches. The pin is loud when it is empty, because it then
	// says nothing about each of the three targets, and the walk of .github
	// stops when it never arrives at the steps the tests run. On 2026-11-18 a
	// version of MinGW-w64 changed in the pin, the reader's call taken out of
	// those steps and the compiler's sections taken out of the window's row
	// were each caught once by hand. The reader itself is a shell script on
	// the runner, and tools/noty/atrapa-mapy.ps1 runs it on three real maps
	// and their spoiled copies.
	{"the compiler's own code in the window is the code its notices answer for, and a build reads the linker's map", "TestTheCompilersOwnCodeInTheWindowIsTheCodeItsNoticesAnswerFor", "internal/guard", ByProbe},
	{"the toolchain check sees a library nobody read, a gap in the pin, a section at another version and a build that skips the reader", "TestTheToolchainGuardCanFail", "internal/guard", ByProbe},

	// The bill of materials (DEC-328). Each test below runs the command's
	// checks on faults planted in fixtures. The tests that read the real
	// notices and the real .github/opengl run the same parser, and on
	// 2026-11-18 a section back at "Public domain." in the window's copy, NCSA
	// taken out of the renderer's sentence and the icons taken out of the
	// table of works were each caught once by hand. The document they render
	// is held to two golden files that pyspdxtools from spdx-tools 0.8.5
	// accepted that day, and the same validator rejected four documents
	// broken on purpose.
	{"the bill of materials refuses a build that links a module, a version or a toolchain the notices of its program do not name", "TestEveryDisagreementIsReported", "cmd/sbom", ByProbe},
	{"the bill of materials refuses notices it cannot read whole: an identifier nobody read on the SPDX lists, a text without its words, a work in the wrong place", "TestNoticesThatCannotDescribeABuildAreRefused", "cmd/sbom", ByProbe},
	{"the software renderer is described with the build of the window it travels beside, and with no other", "TestTheRendererGoesWithTheBuildItTravelsBeside", "cmd/sbom", ByProbe},
	// The three that read the real tree first ask their check about the tree
	// with one fault planted in it, and then about the tree as it is.
	{"the notices this tree ships can describe a build, with every text without an SPDX identifier and every work where the table says", "TestTheNoticesInThisTreeDescribeABuild", "cmd/sbom", ByProbe},
	{"the software renderer's notices this tree keeps are read whole, NCSA among their licences", "TestTheRenderersNoticesInThisTreeAreRead", "cmd/sbom", ByProbe},
	{"builds that link what the shipped notices name are described, and the same builds with the toolkit at another version are refused", "TestTheShippedNoticesDescribeABuildThatLinksWhatTheyName", "cmd/sbom", ByProbe},

	// The owner's decision of 2026-11-18 that --license ends with those
	// notices. Both tests ask their check for a planted fault first, and on
	// the same day a report without the notices and a copy with one changed
	// byte were each caught once by hand.
	{"the notices compiled into each binary are its notices file in the root, byte for byte", "TestTheEmbeddedNoticesAreTheOnesInTheRoot", "internal/license", ByProbe},
	{"--license ends with those notices, whole, and its machine readable form carries them", "TestLicenseEndsWithTheThirdPartyNotices", "internal/cli", ByProbe},

	// The same for the window, whose About screen is its --license. Both
	// tests ask their check about a planted fault first, and on 2026-11-18 a
	// report built without the notices failed both once by hand.
	{"the About screen saves the window's notices, whole, with a section for every embedded asset", "TestTheScreenWritesTheNoticesOfWhatItEmbeds", "internal/gui/about", ByProbe},
	{"the report the About screen saves carries the window's notices", "TestTheScreenOffersTheReportInTheFormAMachineReads", "internal/gui/about", ByProbe},

	// The release workflow and its scripts (DEC-329). Every test below plants
	// one fault in a copy of the real files first, and stops when the text it
	// plants in is no longer there, so a check that reads nothing or a file
	// that moved away from what it reads fails rather than passes. On
	// 2026-11-18 the call of the map's reader taken out of build_window.sh
	// was caught once by hand in the real tree. What the scripts DO is asked
	// of them by running them, on the three systems, and on the runners by
	// the workflow itself on every push that changes them.
	{"the release builds and packs the targets the notices are checked for, and the window job builds the window's", "TestTheReleaseBuildsTheTargetsTheNoticesAreCheckedFor", "internal/guard", ByProbe},
	{"the windows the window job builds reach the archives, and the renderer's notices in them are the ones the bill of materials reads", "TestTheWindowsAndTheirRendererReachTheArchives", "internal/guard", ByProbe},
	{"every workflow names each action by a commit with its release beside it", "TestEveryWorkflowPinsItsActionsToACommit", "internal/guard", ByProbe},
	{"every workflow keeps no token after a checkout, limits every job, says what its token may do and gives a test of the whole tree a timeout", "TestEveryWorkflowKeepsItsHabits", "internal/guard", ByProbe},
	{"an action of our own names the actions it uses by a commit", "TestOurOwnActionsPinWhatTheyUse", "internal/guard", ByProbe},
	{"the tests run the same steps on three systems, and the workflow the website waits for asks for no Mac", "TestTheTestsRunOnEverySystemAndTheWebsiteWaitsForNoMac", "internal/guard", ByProbe},
	{"a script a workflow or a release script runs is handed to its interpreter and is in the tree", "TestAScriptAWorkflowRunsIsHandedToItsInterpreter", "internal/guard", ByProbe},
	{"the release opens an empty draft behind the tag and its three checks, with a note that says how to check a download", "TestTheReleaseWorkflowOpensADraftAndPublishesNothing", "internal/guard", ByProbe},
	{"the bill of materials is read by SPDX's own validator, installed from files pinned by their bytes", "TestTheBillOfMaterialsIsReadBySPDXsOwnValidator", "internal/guard", ByProbe},
	{"the bundle on macOS names the author the Windows resources name, and its icon is in the tree", "TestTheMacBundleSaysWhatTheWindowsResourcesSay", "internal/guard", ByProbe},

	// The signing of a release (DEC-330). The same shape: each test plants
	// one fault in a copy of the real files first and stops when the text it
	// plants in is gone. What the signing script DOES is asked of it by
	// running it: on 2026-11-18 its checks of a signed file ran on the two
	// libraries of the software renderer as the same card signed them for
	// another project's release, and refused six faults planted in them, and
	// the Mac's script refused its own wrong inputs on the Mac.
	{"each certificate a release is signed with is pinned once, by a digest with a date, and the signing script reads that copy", "TestThePinnedCertificatesAreDigestsWithADate", "internal/guard", ByProbe},
	{"the signing script signs the archives the release builds, reads the renderer's files from their pin and names this repository", "TestTheSigningScriptSignsTheArchivesTheReleaseBuilds", "internal/guard", ByProbe},
	{"the note, the attestation workflow, the verifier and the bill of materials name one SPDX version", "TestEveryFileNamesThePredicateTheDocumentIs", "internal/guard", ByProbe},
	{"nothing after the build publishes a release, and both steps that add files ask whether it is still a draft", "TestTheSigningLeavesTheReleaseADraft", "internal/guard", ByProbe},

	// The Windows installer (DEC-331). The same shape again. What the
	// installer DOES is asked of Windows by check_msi.ps1, which ran on
	// Windows Server 2025 on 2026-11-21 before these were written, and failed
	// there on a package built without the line the shape guard holds first.
	{"the installer template is the shape that was measured: for every account, upgrades after the new files, nothing running closed, one PATH entry and one shortcut", "TestTheInstallerIsTheShapeThatWasMeasured", "internal/guard", ByProbe},
	{"the installer's upgrade code, file name, product name, publisher and WiX are one value each wherever they are written", "TestTheInstallerIsNamedTheSameEverywhere", "internal/guard", ByProbe},
	{"every place that builds, installs, signs or expects the installer asks the same question of a release candidate", "TestEveryPlaceAsksTheSameQuestionOfACandidate", "internal/guard", ByProbe},
	{"the signing builds the installer after the card and before the checksums, and the draft waits for the job that installs it", "TestTheSigningBuildsTheInstallerAfterTheCardAndBeforeTheSums", "internal/guard", ByProbe},

	// The WinGet and Chocolatey packages (DEC-377). The same shape again.
	// What the packages DO is asked of Windows by check_chocolatey_packages.ps1
	// in CI and by hand before a submission, and the renderer's refusals by
	// check_package_refusals.ps1, which failed on 2026-12-15 on a renderer
	// planted to accept a release candidate.
	{"the package templates are the shape that was measured: the installer before the archive, the archive found by PATH, checksums, nothing running ended", "TestThePackagesAreTheShapeThatWasMeasured", "internal/guard", ByProbe},
	{"every package template is ASCII, carries no version of its own and is read by a guard", "TestThePackageSourcesAreASCIIAndCarryNoVersion", "internal/guard", ByProbe},
	{"the package renderer reads the installer's values instead of copying them, says the licence the programs say, and keeps the four package names", "TestThePackagesTakeTheirValuesFromWhereTheyLive", "internal/guard", ByProbe},

	// The check of a published release (B-419 (f)). The same shape again.
	// What its steps DO was asked of them on 2026-11-23 by running them on the
	// signing script's rehearsal of an unsigned build and on another project's
	// signed release, before these were written.
	{"the verifier of a published release reads and changes nothing, and starts on a published release or by hand", "TestTheVerifierOnlyReads", "internal/guard", ByProbe},
	{"every check of a published release goes on after a failure and is read by the verdict through its outcome", "TestNoReleaseCheckCanHideTheOnesBehindIt", "internal/guard", ByProbe},
	{"the verifier asks for every file the signing script makes, expects what it signs and reads the pins it reads", "TestTheVerifierChecksWhatTheSigningScriptMakes", "internal/guard", ByProbe},

	// What a person reads before downloading (B-394). The same shape again.
	{"the README names every archive the signing script makes, the installer and the checksum file, and the download page shows its table", "TestTheReadmeAndTheDownloadPageNameWhatAReleaseShips", "internal/guard", ByProbe},
}
