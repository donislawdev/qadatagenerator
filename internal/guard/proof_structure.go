package guard

// structureGuards is the part of the register about how the program is built
// rather than about what it does: which part may know about which, what may
// reach outside this machine, what may run beside what, and how large a piece
// may grow. Each of these rules is read off the source or off the finished
// program, so a change that breaks one is seen before anybody runs anything.
var structureGuards = []Guard{
	// --- which part of the program may know about which ---------------------
	{"every package stands in one part of the program and imports only what that part may use", "TestRepositoryRespectsTheLayers", "internal/guard", ByMutation},
	{"a package with no part, a part using what it may not, a permission nobody uses and an inside that reads the clock are each seen", "TestTheLayerGuardSeesEveryWayTheTableAndThePackagesDisagree", "internal/guard", ByProbe},
	{"a module written elsewhere is imported only in the packages it was let into", "TestModulesFromElsewhereStayWhereTheyWereLetIn", "internal/guard", ByProbe},
	{"a module nobody let in, one used beyond its packages and an entry nobody uses are each seen", "TestTheRegisterOfModulesFromElsewhereIsReadBothWays", "internal/guard", ByProbe},
	{"an indirect import is found, not only a direct one", "TestReachFindsAnIndirectPath", "internal/guard", ByProbe},
	{"the command line binary never pulls in the window", "TestCommandLineBinaryNeverReachesTheWindow", "internal/guard", ByMutation},
	{"the window is present enough for that isolation to mean something", "TestTheWindowIsPresentEnoughForTheIsolationToMeanSomething", "internal/guard", ByProbe},
	{"the guards themselves never ship inside the product", "TestGuardsShipWithNoBinary", "internal/guard", ByMutation},
	{"the independent validators never ship inside the product", "TestTheIndependentValidatorsShipWithNoBinary", "internal/guard", ByMutation},
	{"a test file importing a test only package is not a finding", "TestTestOnlyIgnoresTestFiles", "internal/guard", ByProbe},
	{"a rule about a package that is gone is reported, not passed", "TestHasSeesTheDifferenceBetweenAbsentAndClean", "internal/guard", ByProbe},
	{"the import scan actually read the tree from disk", "TestGuardsAreActuallyLoadedFromDisk", "internal/guard", ByProbe},

	// --- how large a piece may grow (DEC-93, DEC-145) -----------------------
	//
	// Probes. The limits are met by a file built to stand on them and broken by
	// one step further, and the test over the product stops when it measured
	// fewer files or functions than the product has.
	{"no function, file or nesting in the product has grown past its limit, and the long functions stay few", "TestNothingInTheProductHasGrownPastItsLimit", "internal/guard", ByProbe},
	{"the limit on size counts code, so explaining costs nothing", "TestALimitOnSizeCountsCodeAndNotExplanation", "internal/guard", ByProbe},
	{"nesting is measured the way a person sees it indented", "TestNestingIsWhatAPersonSeesIndented", "internal/guard", ByProbe},
	{"each limit on size passes what stands on it and refuses one step more", "TestEachLimitOnShapeStopsWhatIsOneStepOverIt", "internal/guard", ByProbe},

	// --- nothing leaves this machine: what we import and what we link -------
	//
	// The scan of imports answers for the lines written here, and the finished
	// program answers for every module inside it, which is where a way out
	// that nobody here wrote would come from.
	{"no package can reach outside this machine", "TestRepositoryOpensNothing", "internal/guard", ByMutation},
	{"the scanner sees an import that reaches outside", "TestNetworkCatchesAnImportThatReachesOutside", "internal/guard", ByProbe},
	{"parsing an address is not talking to one", "TestNetworkAllowsAddressParsing", "internal/guard", ByProbe},
	{"network code outside the standard library is caught too", "TestTheNetworkGuardSeesNetworkPackagesOutsideTheStandardLibrary", "internal/guard", ByProbe},
	{"a name that merely looks like a network package is not a finding", "TestTheNetworkGuardDoesNotFireOnNamesThatMerelyLookAlike", "internal/guard", ByProbe},
	{"the scanner reports a dependency that reaches outside", "TestNetworkReportsADependencyThatReachesOutside", "internal/guard", ByProbe},
	{"the limit of the import scan is stated where it runs", "TestTheNetworkGuardOnlySeesImportsWrittenHere", "internal/guard", ByProbe},
	{"nothing linked into the command line program can leave this machine, on any system it is released for", "TestNothingInTheCommandLineProgramCanLeaveThisMachine", "internal/guard", ByProbe},
	{"every package linked into the window that could leave this machine is known, with the module that brings it", "TestEveryWayOutInTheWindowIsKnown", "internal/guard", ByProbe},
	{"a way out inside a module is seen in the finished program", "TestAWayOutInsideAModuleIsSeenInTheFinishedProgram", "internal/guard", ByProbe},
	{"a module with a way out nobody listed and an entry with none left are both seen", "TestTheRegisterOfWaysOutIsReadBothWays", "internal/guard", ByProbe},
	{"every web address written in the product stands in a file that says what it is for", "TestEveryAddressInTheProductSaysWhatItIsFor", "internal/guard", ByProbe},
	{"an address is seen wherever it stands, and an entry for a file with none is reported", "TestTheAddressGuardSeesAnAddressWhereverItStands", "internal/guard", ByProbe},

	// --- the one exception to the ban on reaching the operating system -------
	//
	// The termination signal has no name outside package syscall, and that
	// package is refused everywhere because it can do whatever the system can.
	// The allowance is therefore a file and a list of identifiers rather than a
	// package, and these guards close it from both ends.
	{"the operating system is not reachable outside the one name that is allowed", "TestTheProductNamesSyscallOnlyWhereItIsAllowed", "internal/guard", ByMutation},
	{"the exception covers one package in the network rule and no more", "TestTheNetworkRuleStillRefusesSyscallOutsideTheAllowedPackage", "internal/guard", ByMutation},
	{"the scanner sees a file nobody allowed", "TestSyscallScannerSeesAFileNobodyAllowed", "internal/guard", ByProbe},
	{"the scanner sees a name outside what the allowance covers", "TestSyscallScannerSeesANameOutsideTheAllowance", "internal/guard", ByProbe},
	{"the file that loads the renderer loads nothing but the files of the renderer", "TestTheFileThatLoadsTheRendererLoadsNothingElse", "internal/guard", ByProbe},
	{"an allowance for a file that stopped using it is reported rather than left open", "TestSyscallAllowanceNeverNamesAFileThatDoesNotUseIt", "internal/guard", ByProbe},
	{"a test may reach the system where the product may not", "TestSyscallScannerIgnoresTests", "internal/guard", ByProbe},
	{"the scan actually reached the product", "TestTheSyscallScanReachesTheProduct", "internal/guard", ByProbe},
	{"a name taken from syscall under another name of the package is still seen", "TestSyscallScannerFollowsThePackageUnderAnotherName", "internal/guard", ByProbe},

	// --- C and the module of system calls, the same door wider (DEC-321) ------
	//
	// A file importing C can call any C function and write one above the
	// import, and golang.org/x/sys does for every system what syscall does. The
	// window calls Windows through C in one file, so that file is an allowance
	// of names like the syscall ones, and its comment above the import may hold
	// only build lines and system headers.
	{"every way of calling the system is refused, and a look-alike is not", "TestTheNetworkGuardRefusesEveryWayOfCallingTheSystem", "internal/guard", ByProbe},
	{"C is called only in the one file, and only for the names it lists", "TestTheProductCallsCOnlyWhereItIsAllowed", "internal/guard", ByMutation},
	{"the scan for C actually reached the product", "TestTheCScanReachesTheProduct", "internal/guard", ByProbe},
	{"a file calling C with no allowance, and a name beyond its entry, are seen", "TestCScannerSeesAFileNobodyAllowedAndANameBeyondItsEntry", "internal/guard", ByProbe},
	{"C and flags written above the import are seen, and the named linker flag with system headers is not", "TestCScannerSeesCWrittenAboveTheImport", "internal/guard", ByProbe},
	{"C a file may write is held to its listed words, and a directive, a hidden word or a call to an address is seen", "TestCScannerHoldsCAFileWritesToItsWords", "internal/guard", ByProbe},
	{"the exception for C covers one package in the network rule and no more", "TestTheNetworkRuleStillRefusesCOutsideTheAllowedPackage", "internal/guard", ByProbe},

	// --- what reaches the system with no import to show for it (DEC-322) ----
	//
	// The go command compiles assembly and C beside the Go files and links any
	// .syso, the compiler obeys go:linkname, and unsafe can call any address.
	// None of it is an import the rules above read, so each is read here.
	{"the go command compiles nothing of ours beside Go but resources", "TestTheProductCompilesNothingBesideGoButResources", "internal/guard", ByProbe},
	{"a file the go command compiles beside Go is seen, and a .syso beyond resources too", "TestTheScanBesideGoSeesWhatTheGoCommandCompiles", "internal/guard", ByProbe},
	{"only the compiler directives on the list stand in our files", "TestTheProductWritesOnlyTheCompilerDirectivesItMay", "internal/guard", ByProbe},
	{"a directive is seen wherever it stands, and what only looks like one is not", "TestTheDirectiveScanSeesWhatTheCompilerReads", "internal/guard", ByProbe},
	{"unsafe is imported in the one file only, for the names it lists", "TestTheProductImportsUnsafeOnlyWhereItIsAllowed", "internal/guard", ByProbe},
	{"a blank import of unsafe and a name beyond the entry are seen", "TestUnsafeScannerSeesABlankImportAndANameBeyondTheEntry", "internal/guard", ByProbe},
	{"the exception for unsafe covers one package in the network rule and no more", "TestTheNetworkRuleStillRefusesUnsafeOutsideTheAllowedPackage", "internal/guard", ByProbe},
	{"the session bus is spoken to in the one file only, for the names and strings it lists", "TestOnlyThePortalChooserSpeaksToTheBus", "internal/guard", ByProbe},
	{"a file nobody allowed, a method beyond the entry and a stale string on the bus are seen", "TestTheBusScannerSeesAFileAMethodAndAStaleWord", "internal/guard", ByProbe},

	// --- what may run beside what -------------------------------------------
	{"no concurrency enters the product without a decision", "TestTheProductStartsNoConcurrentWorkWithoutSayingSo", "internal/guard", ByMutation},
	{"the scanner sees every way of starting concurrent work", "TestConcurrencyNoticesEachWayOfStartingWork", "internal/guard", ByMutation},
	{"the scanner reads syntax rather than prose", "TestConcurrencyStaysQuietAboutProse", "internal/guard", ByMutation},
	{"a file on the allow list is exempt and nothing else is", "TestConcurrencyRespectsTheAllowList", "internal/guard", ByProbe},
	{"the concurrency scan actually reached the product", "TestTheConcurrencyScanReachesTheProduct", "internal/guard", ByProbe},
}
