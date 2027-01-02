# KEP-2.15 tests

What proves the prototype, at commit `65df55234` of `feat/cluster-operations`. A test's name says the behaviour it covers.

- [Against a live hub](#against-a-live-hub)
- [Running the live tests](#running-the-live-tests)
- [Without a cluster](#without-a-cluster)

## Against a live hub

### One hub, no Tenants

`test/e2e-application-test/operation_test.go`, with the manifests in [examples/one-hub](examples/one-hub/).

**`test/e2e-application-test/operation_test.go`**

- restarts the target Deployment, and only reaches phase Succeeded once the Job completes
- restarts a failed step with its attempt history preserved, and also allows restarting an already-succeeded step
- suspends and resumes a running workflow
- a --step restart re-reads a prior step's original output, not a recomputed one
- deletes a terminal Operation after its TTL elapses, but never one that's merely Suspended
- resolves Application-scope context against the source Application, with no component
- runs a None-scope Operation with no target at all
- runs its steps as the account its template names, and no more than that account may
- waits before the step its template says, until somebody else approves it
- runs one Operation at a time on a target, and lets the target go when one is over, deleted or has lost it
- has the Application leave what a run changes until it is over, where its template says so
- starts an Operation for each component a step selects, and ends them with it
- has an addon wait until what it runs is wound down, and leaves it stuck without the hook
- has an addon stay at its version until what comes before the upgrade has succeeded
- refuses at apply what its invoker may not run, and what does not fit the template

### A hub with a joined cluster and Tenants

`test/e2e-tenancy-test/tenancy_test.go`. Those that run Operations, and what each applies from [examples/tenants](examples/tenants/):

| It | Applies |
|---|---|
| checks an Operation as its invoker: the template, the Application, the clusters | `operations.yaml` |
| runs its own templates and the hub's as the project, and one naming an account as that, once the project grants it what it requires | `operation-run.yaml`, `touch.yaml` |
| neither writes nor runs a project's own templates once its Tenant takes them away, and still runs the hub's | `operation-run.yaml` |
| runs an Operation in each cluster its target is in, and again in the one where it failed | `operation-clusters.yaml`, `operation-dispatch.yaml` |
| has an Application leave all of its components alone in each cluster while an Operation on it goes on | `operation-pause.yaml` |
| runs an Operation on a component as an override policy has it in each cluster | `operation-overrides.yaml` |
| lets in who a component names, to run a loop, look into its passes and restart one | `operation-loop.yaml` |
| lets a step reach another cluster if whoever runs the Operation may operate there | `operation-reach.yaml` |
| fails over from one cluster to another once two people approve, and back once somebody says so | `operation-failover.yaml` |
| migrates a component to another crate, a cluster at a time, with its data | `operation-migration.yaml` |
| has a Tenant that is removed wait for its Operation, which keeps its data | `operation-removal.yaml` |
| has a new version of a blueprint wait in each Tenant for its Operation, after the Tenant above it | `operation-tenant-upgrade.yaml` |
| has an Application that is deleted wait for its Operation, which backs it up in each cluster | `operation-clusters.yaml`, `operation-app-removal.yaml` |
| has a component wait for its Operation in each cluster it leaves, and nothing else | `operation-clusters.yaml`, `operation-component-removal.yaml` |
| deletes an Application with its namespace, whatever its removal would run | `operation-clusters.yaml`, `operation-app-removal.yaml` |
| runs an Operation for whoever is in the role, and a restart for whoever makes it | `operation-sessions.yaml` |

`base.yaml` and `projects.yaml` are applied first for all of them: the Tenants, their Projects, the people and the definitions.

### What somebody may do with a run

Tried by hand on a hub with Tenants and its audit log on. Eleven people with different roles asked about 13 runs, and all 780 answers were what a dry run of the same request got. Asking left no refusal in the log, and the dry runs left 885. In VelaUX, three people had a run that waits for approval open: none left a refusal until one of them, who may not approve, asked to. With KubeVela's API server stopped the same buttons were shown.

### Clusters

Scope `Cluster` and its hooks have unit and envtest tests only. They were tried by hand on a hub with a cluster made by a blueprint, with the manifests in [examples/clusters](examples/clusters/): a blueprint with two revisions, a hook for each change, and the same with a pool's own Operations before them.

1. Move the cluster to the second revision. It stays on the first with `UpgradeHeld`, reason `WaitingForOperation`, until the run gets to `upgrade-target`.
2. Make the hook's step fail. The condition goes to `OperationFailed`, and the cluster stays where it is. Restart it, and it moves.
3. Delete the cluster. It stays with `RemovalHeld` while the hook runs, and its planes go only after.
4. Take `cluster.oam.dev/removal` off as somebody who may update the cluster and not skip. It is refused. Delete the template and try again. It is still refused.

## Running the live tests

```bash
# One hub
helm upgrade --install kubevela charts/vela-core -n vela-system --create-namespace \
  --set admissionWebhooks.enabled=true --set operations.enabled=true \
  --set featureGates.enableCelExpressions=true --set featureGates.enableAddonComponent=true
go test ./test/e2e-application-test --ginkgo.focus "Operation"

# A hub with Tenants, and a joined cluster called "spoke" labelled team=payments and region=eu
helm upgrade --install kubevela charts/vela-core -n vela-system --create-namespace \
  --set multicluster.enabled=true --set featureGates.enableCelExpressions=true \
  --set tenancy.enabled=true --set tenancy.accessMode=enforce --set tenancy.projectMode=enforce-where-defined \
  --set operations.enabled=true --set applicationRevisionLimit=5
SPOKE_KUBECONFIG=<the joined cluster's> KUBECONFIG=<the hub's> go test ./test/e2e-tenancy-test
```

- Apply `charts/vela-core/crds/` first on a hub that had an older KubeVela: Helm doesn't update them, and a field the CRD lacks is dropped as it is written, with no error.
- Two k3d clusters on one Docker network are enough. The joined cluster's API server needs its own name in its certificate (`--tls-san`), and the hub's credential there needs to be allowed to impersonate.
- For a cluster with a blueprint, add `--set featureGates.enableClusterInfrastructure=true`.
- `vela-core` and its API server share an image tag in development, so a rebuilt one reaches the pods only after a `rollout restart`.

## Without a cluster

`go test` with `KUBEBUILDER_ASSETS` set to envtest's 1.31 binaries. Those with a `suite_test.go` start an API server.

**`pkg/oam/operation/approval_test.go`**

- `TestWhatWaitsForApproval`

**`pkg/oam/operation/awaits_test.go`**

- `TestAStepThatWaitsForApprovalLetsNothingGo`
- `TestAnUpgradeThatWasNotApprovedDoesNotGo`

**`pkg/oam/operation/clusters_test.go`**

- `TestPlacements`
- `TestPlacementsOfAComposition`

**`pkg/oam/operation/dispatch_test.go`**

- `TestWhatADispatchStepMaySay`
- `TestATemplateReachesThoseBesideItBeforeThePlatforms`
- `TestOnlyATemplateForComponentsIsDispatched`
- `TestATemplateReachesOnlySoMany`
- `TestReachingAroundACircleEnds`
- `TestChildNames`
- `TestAChildIsMadeOfItsParentAndItsStep`
- `TestAParentAnswersForWhatItsChildrenDo`
- `TestAComponentTypeIsMatchedWhateverItsVersion`
- `TestHowManyChildrenMustSucceed`
- `TestWhatATemplateMayWaitForCountsEveryRule`

**`pkg/oam/operation/expressions_test.go`**

- `TestWhichClusterADispatchStepNames`

**`pkg/oam/operation/identity_test.go`**

- `TestRunsAs`
- `TestRunsAwayAs`

**`pkg/oam/operation/leaving_composition_test.go`**

- `TestWhetherACompositionIsStillThere`

**`pkg/oam/operation/leaving_test.go`**

- `TestWhatTheRemovalOfAComponentMaySay`
- `TestWhichTemplateIsForAComponentThatLeaves`
- `TestTwoForTheSameComponentAreToldOf`
- `TestTheOperationOfAComponentThatLeaves`

**`pkg/oam/operation/leaving_waits_test.go`**

- `TestWhatKeepsAClusterForAComponentThatLeaves`
- `TestOneThatWaitsIsFoundAmongThoseThatDoNot`

**`pkg/oam/operation/migration_test.go`**

- `TestWhatAMigrationMaySay`
- `TestTheMigrationOfAChangeOfType`
- `TestAMigrationIsNotDispatched`
- `TestAMigrationFromSomeLines`
- `TestEachRolloutHasItsOwnMigration`
- `TestWhereAMigrationIs`
- `TestOnlyAMigrationReadsWhatItMoves`
- `TestWhoChangedTheTypeIsOnRecord`
- `TestWhoChangedAComponentIsOnRecord`

**`pkg/oam/operation/offered_test.go`**

- `TestOfferedAreTheTemplatesARunWouldFind`
- `TestParametersAreDescribed`
- `TestARunIsNamedForWhatWhereAndWhen`

**`pkg/oam/operation/parameters_test.go`**

- `TestResolveParameters`
- `TestCheckParameters`
- `TestCheckTargetKind`
- `TestMatchComponent`

**`pkg/oam/operation/pause_test.go`**

- `TestWhereARunPausesItsTarget`
- `TestWhatARunPauses`
- `TestWhichRunsMayPauseAnApplication`

**`pkg/oam/operation/reference_test.go`**

- `TestACratesTemplateIsFoundByItsReference`
- `TestATemplateIsCalledByItsReference`
- `TestACratesTemplateIsDispatchedByItsReference`
- `TestARunOfACratesTemplateHasAName`

**`pkg/oam/operation/removal_test.go`**

- `TestWhatARemovalMaySay`
- `TestTheTemplateOfARemoval`
- `TestTheOperationOfARemoval`
- `TestWhatTheStepsOfARemovalRead`
- `TestAnAddonsRemovalIsItsOwn`
- `TestWhichApplicationIsAnAddon`
- `TestTheTargetIsReadWhereItIs`
- `TestWhatTheStepsOfAnAddonsRemovalRead`
- `TestWhichTemplateIsForAnApplicationsRemoval`
- `TestTheOperationOfAnApplicationsRemoval`
- `TestWhatAnApplicationWaitsForBeforeItsRemoval`
- `TestWhichTemplateIsForAClustersRemoval`
- `TestTheOperationOfAClustersRemoval`

**`pkg/oam/operation/removedby_test.go`**

- `TestWhoTookAComponentOut`
- `TestWhoHadAComponentLeaveACluster`
- `TestARemovalSaysWhoDeletedWhatItIsFor`

**`pkg/oam/operation/repeat_test.go`**

- `TestOnlyWhatSaysItIsIdempotentIsRepeatable`
- `TestAGroupIsAsRepeatableAsWhatItHolds`

**`pkg/oam/operation/selector_test.go`**

- `TestMatchesApplication`

**`pkg/oam/operation/upgrade_test.go`**

- `TestWhatAnUpgradeMaySay`
- `TestWhichUpgradeATemplateIsFor`
- `TestOneTemplateIsForAnUpgrade`
- `TestRangesMeetOnlyWhereAnUpgradeCanBeOfBoth`
- `TestAnUpgradeStartsAtTheVersionThatFinishedLast`
- `TestTheOperationOfAnUpgrade`
- `TestWhatHoldsAnUpgrade`
- `TestAnUpgradeTriedAgainHasAnOperationOfItsOwn`
- `TestTheCurrentUpgradeIsTheLastOneStarted`
- `TestATemplateWrittenMidRolloutHoldsNothing`
- `TestWhichTenantUpgradeATemplateIsFor`
- `TestTheOperationOfATenantsUpgrade`
- `TestWhichClusterUpgradeATemplateIsFor`
- `TestTheOperationOfAClustersUpgrade`

**`pkg/controller/core.oam.dev/v2alpha1/operation/approval_test.go`**

- `TestATemplateThatAsksForNoApprovalWaitsForNobody`
- `TestARunWaitsBeforeItsFirstStepUnlessToldWhichOne`
- `TestAStepWaitsForSomebodyElse`
- `TestAnApprovalTakesAsManyPeopleAsItAsksFor`
- `TestAStepThatWouldBeSkippedAsksNobody`
- `TestWaitingForApprovalIsNotPartOfAStepsTimeout`
- `TestAnApprovalThatNeverComesLapses`
- `TestARestartIsApprovedAgain`
- `TestAGroupWaitsBeforeAnyOfItRuns`
- `TestStepsBesideAHeldOneGoOn`
- `TestAHeldRunIsLookedAtWhenItsApprovalLapses`
- `TestAnApprovalRuleThatMatchesInOneClusterIsForTheRun`
- `TestAnApprovalRuleThatCannotBeWorkedOutApplies`
- `TestApprovalRulesApplyWhereTheirContextCannotBeRead`
- `TestApprovalRulesAreWorkedOutWhenTheRunStarts`

**`pkg/controller/core.oam.dev/v2alpha1/operation/cluster_test.go`**

- `TestAnOperationReadsTheClusterItIsAgainst`
- `TestARunFailsWhereItsClusterGoes`
- `TestAStepSeesWhatTheOneBeforeItDidToTheCluster`
- `TestAClustersRemovalOutlivesIt`

**`pkg/controller/core.oam.dev/v2alpha1/operation/clusters_test.go`**

- `TestAnOperationRunsInEachCluster`
- `TestAFailureInOneClusterLeavesTheOthers`
- `TestADisconnectedClusterDoesNotHoldUpTheOthers`
- `TestAClusterThatDisconnectsMidRunIsTriedStill`
- `TestFailFastRunsOneClusterAtATime`
- `TestFailFastWaitsForApprovalOfTheClusterItIsAt`
- `TestOneApprovalIsForEveryCluster`
- `TestATargetIsTakenInEveryClusterBeforeTheFirstStep`
- `TestAClusterOutOfReachHoldsUpNoOther`
- `TestAClusterTheTargetLeavesFailsAlone`
- `TestAStopInOneClusterIsInDoubtThereOnly`
- `TestARequestComesBeforeTheNextCluster`
- `TestARestartInOneClusterWaitsForThatOneOnly`
- `TestFailFastIsSuspendedWithTheClusterItIsAt`

**`pkg/controller/core.oam.dev/v2alpha1/operation/context_namespace_test.go`**

- `TestContextNamespaceIsWhereTheTargetRuns`

**`pkg/controller/core.oam.dev/v2alpha1/operation/controls_test.go`**

- `TestARunOnceTemplateRunsOnceInTheHub`
- `TestAControlIsDoneOnceForAnApplicationInTwoClusters`
- `TestAControlDoesNotWaitForAnother`
- `TestAControlThatCannotBeDoneFailsAndSaysWhy`
- `TestKubeVelaLendsItsAccessToTheHubsTemplatesOnly`
- `TestResumeOrSuspendOneStep`
- `TestRollbackToOneRevision`
- `TestRestartFromOneStep`

**`pkg/controller/core.oam.dev/v2alpha1/operation/definitions_test.go`**

- `TestAnOperationEndsOnTheDefinitionsItStartedWith`
- `TestATargetIsNotReadFromARevisionThatIsNotItsOwn`
- `TestAnOperationWhoseDefinitionsCannotBeRead`
- `TestAChildIsNotStartedWithoutADefinitionItsParentNeverKept`

**`pkg/controller/core.oam.dev/v2alpha1/operation/dispatch_test.go`**

- `TestAStepStartsAnOperationForEachComponent`
- `TestChildrenRunOnAnApplicationThatIsBeingDeleted`
- `TestAChildRunsTheTemplateItsParentTook`
- `TestWhichComponentsAStepSelects`
- `TestWhatFailedChildrenDoToTheStep`
- `TestWhyAChildFailedReachesItsParent`
- `TestChildrenDoNotOutliveTheirStep`
- `TestWhatATimeoutLeavesDecidesTheStep`
- `TestTimeoutsThatAreNotADispatchStepsOwn`
- `TestAChildThatWasOverKeepsHowItEndedPastTheTimeout`
- `TestADeletedOperationTakesItsChildrenWithIt`
- `TestARefusedChildFailsAloneAndAnAbsentWebhookNone`
- `TestARestartRunsTheChildrenAgain`
- `TestAStopBeforeChildrenAreOnRecordRunsNoneTwice`
- `TestAChildDeletedEarlyCountsAsCancelled`
- `TestANameThatIsTakenGetsAnother`
- `TestAChildIsKeptUntilItsParentHasItOnRecord`
- `TestTheParentsApprovalIsForItsChildren`
- `TestWhatOfAChildWakesItsParent`
- `TestRunsAreToldApartByTheirRestarts`
- `TestWhatAnEarlierRunLeft`
- `TestAnOlderOperationsChildrenAreNotOnes`
- `TestTwoWorkflowsActingOnOneClusterNameTheirChildrenApart`
- `TestWhyAWorkflowFailed`
- `TestAChildStartedByARestartIsForWhoeverMadeIt`

**`pkg/controller/core.oam.dev/v2alpha1/operation/expressions_test.go`**

- `TestAStepReadsEveryFieldItsContextOffers`
- `TestExpressionsInAStepAreWorkedOutAsItStarts`
- `TestADispatchStepIsGivenWhatItsExpressionsComeTo`

**`pkg/controller/core.oam.dev/v2alpha1/operation/generator_test.go`**

- `TestResolveTemplateNamespaceFallback`
- `TestResolveTemplatePrefersOwnNamespace`
- `TestResolveTemplateNotFound`
- `TestResolveTemplateAllowsApplicationAndNoneScope`
- `TestResolveTargetNoneScope`
- `TestResolveTargetMustFitTheScope`
- `TestBuildWorkflowInstancePassesTheTemplatesMode`
- `TestBuildWorkflowInstanceCarriesForwardPreviousStatus`
- `TestOperationWorkflowStatusFromEngineCarriesForwardAttempts`
- `TestRecordStepCompletion`
- `TestToEngineStatusUnwrapsSteps`
- `TestStepRestartAttemptHistoryRoundTrip`
- `TestAnOperationNobodyAdmittedDoesNotRun`

**`pkg/controller/core.oam.dev/v2alpha1/operation/hold_start_test.go`**

- `TestARunThatStartsSuspendedWaitsToBeResumed`
- `TestARunThatStartsSuspendedIsResumedInEveryClusterAtOnce`
- `TestAStartDelayRunsOutByItself`
- `TestADelayedRunIsCancelledOrStartedAtOnce`
- `TestADelayAndAnApprovalRunOutTogether`
- `TestADelayHoldsTheStepsBeforeAnApproval`
- `TestAChildStartsWhenItsParentStartsIt`

**`pkg/controller/core.oam.dev/v2alpha1/operation/lease_test.go`**

- `TestOneOperationAtATimeOnATarget`
- `TestATemplateMayLetOperationsOverlap`
- `TestARestartWaitsItsTurn`
- `TestALeaseIsHeldByALiveOperationNotByTheClock`
- `TestADeletedOperationLetsItsTargetGo`
- `TestARunWhoseTargetGoesFails`
- `TestOnlyWhatIsAskedWakesTheController`
- `TestLeaseNames`
- `TestOneThatIsCalledOffWaitsForNothing`
- `TestWithOperationsOffOnlyADeletedOneIsLookedAt`

**`pkg/controller/core.oam.dev/v2alpha1/operation/leaving_test.go`**

- `TestAComponentIsReadAsItLeavesAndIsWaitedFor`
- `TestWhatIsWaitedForUntilAComponentHasLeft`
- `TestAComponentThatIsBackIsNotRemoved`
- `TestTheTimeoutOfARemovalEndsOnceItLetsGo`

**`pkg/controller/core.oam.dev/v2alpha1/operation/localdefs_test.go`**

- `TestARunTakesNoTemplateOfAKindTakenAway`

**`pkg/controller/core.oam.dev/v2alpha1/operation/migration_test.go`**

- `TestAMigrationReadsTheOldTypeAndThenTheNew`
- `TestWhatAStepTookAwayIsNotReadAnyMore`
- `TestWhatIsSaidOfAnEarlierRunOfTheStepDoesNotCount`
- `TestAMigrationReadsTheNewTypeInAReconcileOfItsOwn`
- `TestAMigrationNobodyWantsAnyMoreRunsNoStep`
- `TestAMigrationWithoutTheOldRevisionFails`
- `TestOnlyAMigrationMigrates`
- `TestWhatTheRolloutSaysWakesAMigration`
- `TestAChangeWaitsAsLongAsItsTemplateSays`
- `TestAFailedHookIsGivenTheRestOfItsTime`
- `TestARestartStartsTheWaitAgain`
- `TestASkipEndsTheRunAndIsOnRecord`
- `TestASkipOfAFailedRunIsOverWhenItIsAskedFor`
- `TestWhatAPoolWaitsForHasTheTimeThePoolGivesIt`

**`pkg/controller/core.oam.dev/v2alpha1/operation/operation_controller_test.go`**

- `TestSetupRejectsNegativeDefaultOperationTTL`

**`pkg/controller/core.oam.dev/v2alpha1/operation/overrides_test.go`**

- `TestAStepReadsTheComponentAsItsClusterHasIt`
- `TestAStepReadsTheTypeAndTraitsAnOverrideGives`
- `TestAClusterThatCannotBeLookedUpIsWaitedFor`

**`pkg/controller/core.oam.dev/v2alpha1/operation/part_migration_test.go`**

- `TestAPartsMigrationReadsThePart`
- `TestAPartsMigrationNobodyWantsAnyMoreRunsNoStep`
- `TestAHubPartsMigrationRunsAtTheHub`

**`pkg/controller/core.oam.dev/v2alpha1/operation/reach_test.go`**

- `TestAStepReachesTheClustersItsInvokerMayOperateOn`
- `TestAnInvokerIsAskedAboutAgainOnceTheyLoseARole`
- `TestNotBeingAbleToAskIsNoRefusal`
- `TestAuditOnlyTellsOfAClusterAStepMayNotReach`
- `TestAChangesOwnStepsReachOnlyWhereItIs`
- `TestADispatchedOperationIsItsInvokers`
- `TestAnOperationOfNoTargetReadsWhereItRuns`
- `TestAStepIsToldWhatItsInvokerMayDo`
- `TestAStepOfAChangeIsToldWhereItMayGo`
- `TestAuditAnswersYes`
- `TestWhoeverRestartedItIsAskedAbout`

**`pkg/controller/core.oam.dev/v2alpha1/operation/removal_test.go`**

- `TestARemovalWaitsUntilTheTargetIsGone`
- `TestARemovalIsHeldWhileItsOwnStepWaitsForApproval`
- `TestAnotherOfTheNameIsNotWaitedFor`
- `TestAnAddonsRemovalWaitsUntilItsApplicationIsGone`
- `TestAnAddonMayShipTheStepsOfItsRemoval`
- `TestAnApplicationsRemovalBacksItUpAndOutlivesIt`
- `TestAnApplicationsRemovalDispatchesInEachClusterAndTakesNoFailure`

**`pkg/controller/core.oam.dev/v2alpha1/operation/request_test.go`**

- `TestARestartedStepRunsAtOnce`
- `TestARequestThatNoLongerFitsIsRefusedOnRecord`
- `TestTheLastFiftyAttemptsAreKept`
- `TestARequestMadeDuringAStepIsNotLost`

**`pkg/controller/core.oam.dev/v2alpha1/operation/restart_test.go`**

- `TestAnUnsafeStepIsNotRunAgainAfterAStop`
- `TestASafeStepIsRunAgainAfterAStop`
- `TestARunCutShortCanBeEnded`
- `TestAnUnsafeStepDoesNotRunUnrecorded`
- `TestAnUnsafeStepIsNotTriedAgainWhenItFails`
- `TestWhatStepsDidIsRecordedThroughABadSpell`

**`pkg/controller/core.oam.dev/v2alpha1/operation/session_test.go`**

- `TestAnOperationIsRefusedOnceItsSessionEnds`
- `TestOneThatWaitsForATargetIsRefusedOnceItsSessionEnds`
- `TestARunOutlivesItsSession`
- `TestARestartIsRefusedOnceItsSessionEnds`
- `TestARunCutShortInItsFirstStepOutlivesItsSession`
- `TestASkippedStepIsNoStart`
- `TestAChildNeedsNoSession`
- `TestWithSessionsUnreadItNeitherRunsNorIsRefused`

**`pkg/controller/core.oam.dev/v2alpha1/operation/sources_test.go`**

- `TestAStepReadsTheTemplatesSources`
- `TestAStepIsSaidToReadOnlyWhatItReads`
- `TestASourceStaysAsItWasReadForTheRun`
- `TestASensitiveFieldOfASourceIsKeptInASecretOfTheOperation`
- `TestAWholeRestartReadsTheSourcesAnew`
- `TestASourceIsNotReadAsTheStepsIdentity`
- `TestASourceThatCannotBeReadFailsTheStepAndSaysSo`
- `TestASourceReadsAsTheNamespaceItsDefinitionIsIn`
- `TestPinSourceDefinitions`
- `TestARestartFromAStepReadsItsSourcesAnewOnlyWhenAsked`
- `TestAStepRestartedAloneIsTheOnlyOneToRun`
- `TestAPassOfALoopRunsAgain`

**`pkg/controller/core.oam.dev/v2alpha1/operation/start_test.go`**

- `TestStepsActAsTheTemplatesIdentity`
- `TestStepsActAsTheAccountTheTemplateNames`
- `TestAnOperationKeepsTheAccountItStartedAs`
- `TestStepsReachOtherClustersAsComponentsDo`
- `TestAStepIsTheTemplatesNotTheOperationsNamespaces`
- `TestAStepMayNotActAsKubeVela`
- `TestPinStepDefinitions`
- `TestTheTargetIsReadAgainAfterAStep`
- `TestARestartActsAsWhoeverMadeIt`

**`pkg/controller/core.oam.dev/v2alpha1/operation/ttl_test.go`**

- `TestSweepTTL`
- `TestSweepTTLDoesNotDeleteARacedRestart`

**`pkg/controller/core.oam.dev/v2alpha1/operation/upgrade_test.go`**

- `TestAnUpgradeWaitsUntilTheNewVersionIsRolledOut`
- `TestAnUpgradeEndsWhereTheAddonGoesElsewhere`
- `TestATenantsUpgradeWaitsUntilItsVersionIsSetUp`
- `TestATenantsUpgradeEndsWhereItGoesElsewhere`
- `TestAClustersUpgradeWaitsUntilItsVersionIsHealthy`
- `TestAClustersUpgradeEndsWhereItGoesElsewhere`

**`pkg/controller/core.oam.dev/v2alpha1/operation/writestatus_test.go`**

- `TestAStepRecordsOnTheOperationsTargetInEachCluster`
- `TestAComponentsRecordNamesIt`
- `TestARunOnceRecordIsOfNoCluster`
- `TestWhatCannotBeRecordedFailsTheStep`

**`pkg/workflow/operation/ask_test.go`**

- `TestAskSendsAllOfARequestAndNothingOfTheLast`

**`pkg/workflow/operation/controls_test.go`**

- `TestOneStepIsControlled`
- `TestAResumedStepThatIsOverIsResumedAlready`
- `TestTheAccountControlsTheWorkflowAndKubeVelaItsRollouts`
- `TestAnAccountThatMayNotLeavesTheRolloutsBe`
- `TestAControlReadsAgainAfterAConflict`
- `TestAControlDoneTwiceIsDoneOnce`
- `TestTerminate`
- `TestWhatCannotBeControlled`
- `TestKubeVelaRollsBack`
- `TestKubeVelaRestartsFromOneStep`

**`pkg/workflow/operation/loop_restart_test.go`**

- `TestARestartFromAPassOfALoop`
- `TestAPassRunsAloneOnlyWhereTheRestIsOver`
- `TestALoopIsAsSafeToRunAgainAsWhatItRepeats`
- `TestInParallelARestartTakesTheStepsThatReadItsOutput`

**`pkg/workflow/operation/only_test.go`**

- `TestAStepRunsAloneOnlyWhereTheRestIsOver`
- `TestWhatOnlyAndRefreshInputsGoWith`
- `TestOnlyTheStepRunAloneIsAskedToBeSafe`
- `TestAStepRunAloneLeavesTheRestAsItWas`
- `TestARestartThatRefreshesDropsWhatTheRunReadOfItsSources`
- `TestARefusalSaysWhichStepsAreInTheWay`

**`pkg/workflow/operation/operation_test.go`**

- Suspend workflow
- Resume workflow
- Terminate workflow
- Restart workflow
- Resume workflow from step
- Restart workflow from step
- Restart workflow from step with a context ConfigMap
- Rollback workflow

**`pkg/workflow/operation/operation_v2alpha1_test.go`**

- `TestOperationSuspend`
- `TestOperationResume`
- `TestOperationTerminate`
- `TestOperationRestartGuards`
- `TestOperationRestartWholeWorkflow`
- `TestOperationRestartFromStep`
- `TestWhatMayBeAskedOfARun`
- `TestARunThatNeverStartedStartsOver`
- `TestAskingReplacesTheWholeRequest`
- `TestAnUnsafeStepRunsAgainOnlyByForce`
- `TestWhatMayBeAskedOfOneCluster`
- `TestARestartForgetsTheChildrenOfTheStepsItRunsAgain`
- `TestWhatMayBeAskedAboutChildren`
- `TestAChildItsParentRestartsIsNotApprovedAgain`
- `TestAMigrationThatSucceededIsNotRunAgain`
- `TestWhoeverChangedTheTypeDoesNotApproveItsMigration`
- `TestOnlyAChangeThatWaitsIsLetGoOnWithoutItsOperation`
- `TestARemovalThatSucceededIsNotRunAgain`
- `TestAnUpgradeThatSucceededIsNotRunAgain`
- `TestARestartOfAChangeStaysKubeVelas`
- `TestWhatAPoolWaitsForIsSkippedAndNotRunAgain`

**`pkg/workflow/operation/restart_steps_test.go`**

- `TestRestartingAStepRestartsTheStepsThatReadIt`

**`pkg/workflow/operation/review_test.go`**

- `TestAReviewTheHubCannotAnswerIsNoAnswer`

**`pkg/workflow/operation/rollback_decode_test.go`**

- `TestPublishedRollbackRefusesAnUndecodableRevision`

**`pkg/workflow/operation/rollback_plan_test.go`**

- `TestPlanRollbackNamesWhatItDeletes`
- `TestRollbackNamesTheRevision`
- `TestRollbackToARevision`
- `TestScheduleAndCancelARestart`
- `TestARollbackToARevisionIsDoneOnceForARun`
- `TestARollbackToARevisionIsRefused`

**`pkg/workflow/operation/status_test.go`**

- `TestRecordStatus`

**`pkg/workflow/operation/suit_test.go`**

- `TestAddon`

**`pkg/workflow/operation/trigger_test.go`**

- `TestTriggerOperatorLeavesAFinishedWorkflow`
- `TestTriggerOperatorTerminatesARunningWorkflow`
- `TestTriggerOperatorResumesASuspendedStep`
- `TestTriggerOperatorSuspendsARunningWorkflow`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/answer_test.go`**

- `TestTheAnswerIsWhatTheWebhookSays`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/child_test.go`**

- `TestAChildIsHeldToWhatItsParentTook`
- `TestAChildMayRunOnAnApplicationThatIsBeingDeleted`
- `TestAChildMayNotWaitForItsGrandparent`
- `TestTheWebhookSaysHowDeepAChildIs`
- `TestNobodyElseChangesWhoseChildAnOperationIs`
- `TestAnInvokerIsAskedAboutAllAnOperationMayDispatch`
- `TestAnInvokerIsAskedAboutTheClusterTheirParametersName`
- `TestOnlyKubeVelaRestartsAChildForItsParent`
- `TestAskingOfAChildThatHasNotStarted`
- `TestAnAuthorAnswersForWhatTheirTemplateDispatches`
- `TestWhoeverChangedTheTypeApprovesNothingTheMigrationDispatches`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/clusters_test.go`**

- `TestWhereAnOperationRuns`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/conditions_test.go`**

- `TestAConditionIsCheckedWhenTheTemplateIsApplied`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/expressions_test.go`**

- `TestExpressionsInATemplateAreTypedWhenItIsApplied`
- `TestTheStepAnApprovalIsBeforeIsThere`
- `TestApprovalRulesAreCheckedWhenTheTemplateIsApplied`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/localdefs_test.go`**

- `TestAProjectWritesTemplatesOnlyWhereItsTenantLetsIt`
- `TestATemplateOfAKindTakenAwayDoesNotRun`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/migration_test.go`**

- `TestOnlyKubeVelaMigrates`
- `TestAHubWithoutRevisionsTakesNoMigrations`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/operation_test.go`**

- `TestOperationIsCheckedAsItsInvoker`
- `TestAnInvokerHasTheHubsDefaultUnlessATenantLimitsIt`
- `TestALimitedInvokerIsNotToldOfATemplate`
- `TestAMigrationIsNotInvoked`
- `TestAnOperationMustFitItsTemplate`
- `TestTheInvokerIsWhoeverAsked`
- `TestAnAdmittedOperationKeepsItsSpec`
- `TestWhoeverStepsRunAsMustHoldWhatTheTemplateRequires`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/people_test.go`**

- `TestNobodyApprovesAnOperationOfTheirOwn`
- `TestOnlyTheWebhookSaysWhoIsBehindARole`
- `TestTheCredentialOfARoleIsRecorded`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/pool_test.go`**

- `TestOnlyWhatAPoolRunsSaysThatAPoolWaitsForIt`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/reach_test.go`**

- `TestAClusterThatAStepNamesIsAskedAboutBeforeItRuns`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/removal_test.go`**

- `TestOnlyKubeVelaRemoves`
- `TestOnlyKubeVelaRemovesAnAddon`
- `TestOnlyKubeVelaRemovesAnApplication`
- `TestAnApplicationsRemovalIsAnsweredForByWhoeverMayOperateOnIt`
- `TestARemovalIsAnsweredForByWhoeverMayDeleteTheTarget`
- `TestARemovalIsCheckedWhenItIsWritten`
- `TestOnlyKubeVelaStartsTheOperationOfAComponentThatLeaves`
- `TestTheOperationOfAComponentThatLeavesIsAnsweredForByWhoeverMayOperateOnIt`
- `TestTheTemplateOfAComponentThatLeavesIsCheckedWhenItIsWritten`
- `TestOnlyKubeVelaRemovesACluster`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/sources_test.go`**

- `TestTheSourcesOfATemplateAreCheckedWhenItIsApplied`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/status_test.go`**

- `TestOnlyKubeVelaWritesTheStatusBeyondARequest`
- `TestWhoeverStartsAnOperationIsToldItWillWait`
- `TestWhoeverStartsAnOperationIsToldWhatItWaitsFor`
- `TestARequestIsStampedWithWhoeverMadeIt`
- `TestAuditOnlyWarnsOfAMissingApproveGrant`
- `TestAFailedMigrationIsRestartedByWhoeverOperatesTheApplication`
- `TestASkipTakesAGrantOfItsOwn`
- `TestWhoeverRestartsAnOperationThatRunsAsThemMustHoldWhatItRequires`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/template_test.go`**

- `TestATemplateIsCheckedAsItsAuthor`
- `TestATemplatesRunAsIsCheckedAsItsAuthor`
- `TestAProjectsTemplateIsCheckedAsTheProject`
- `TestAProjectsTemplateReadsOnlySourcesTheProjectMayUse`
- `TestAMigrationIsCheckedWhenItIsWritten`
- `TestALimitedProjectsTemplateIsNotToldOfAStep`
- `TestATemplateCarriesItsScopeAsALabel`

**`pkg/webhook/core.oam.dev/v2alpha1/operation/upgrade_test.go`**

- `TestOnlyKubeVelaUpgradesAnAddon`
- `TestAnUpgradeIsAnsweredForByWhoeverMayUpgradeTheAddon`
- `TestAnUpgradeIsCheckedWhenItIsWritten`
- `TestOnlyKubeVelaUpgradesATenant`
- `TestATenantsUpgradeIsAnsweredForByWhoeverMayChangeIt`
- `TestATenantsUpgradeIsCheckedWhenItIsWritten`
- `TestOnlyKubeVelaUpgradesACluster`
- `TestAClustersUpgradeIsAnsweredForByWhoeverMayRollItOut`
- `TestAClustersUpgradeIsCheckedWhenItIsWritten`

**`pkg/webhook/core.oam.dev/v1beta1/clusterremoval/clusterremoval_test.go`**

- `TestAHeldClusterKeepsItsFinalizer`

### In the packages it changes

**`pkg/controller/core.oam.dev/v1beta1/application/addon_upgrade_test.go`**

- waits for its Operation, with the version there is left as it is
- ends the Operation of a version it no longer moves to
- goes back to the version that is installed when it is cancelled
- has the definitions kept for it there before the new version is rendered
- goes at once where nothing is for it
- says why it is held where no Operation could be made
- ends the Operation when the addon is removed

**`pkg/controller/core.oam.dev/v1beta1/application/app_removal_test.go`**

- waits for its Operation, which stays when it goes
- goes at once where nothing is for it
- is not held half way by a template that is written then
- is held while two templates match it
- runs nothing where its workloads stay
- waits for what somebody started on it, before its Operation and after
- ends a migration that is half way
- is let go when its namespace is
- is refused as the API says

**`pkg/controller/core.oam.dev/v1beta1/application/component_removal_test.go`**

- waits for its Operation while the rest of the Application goes on
- waits for its Operation when placement moves it to another cluster
- stays when it is put back, and its Operation ends
- waits when the Application is deleted, and the rest does not
- waits for the Application's own Operation first

**`pkg/controller/core.oam.dev/v1beta1/application/leaving_moves_test.go`**

- `TestAComponentThatIsMovedWaitsForItsOperation`
- `TestACompositionThatIsMovedWaitsForItsOperation`
- `TestAMoveIsAskedAboutOnceItIsStored`
- `TestAMoveIsNotAskedAboutWhileAnEarlierOneIsStored`
- `TestAMoveWaitsUntilTheComponentIsUpWhereItWent`
- `TestAMoveIsNotAskedAboutUntilItIsSettled`
- `TestWhatAStepPutBackDoesNotMove`
- `TestAMoveThatIsTakenBackEndsItsOperation`
- `TestAComponentStaysWhereAnotherTopologyHasIt`
- `TestAComponentThatIsMovedAgainHasAnotherOperation`
- `TestWhatAMovedComponentNeedsMovesAfterIt`
- `TestAnApplicationThatChangesDuringAMoveKeepsTheOperation`
- `TestDriftIsNotCorrectedInWhatIsMoved`
- `TestWhatIsMovedIsThereUntilItIsGone`

**`pkg/controller/core.oam.dev/v1beta1/application/leaving_test.go`**

- `TestWhichComponentWaitsBeforeItLeaves`
- `TestAComponentLeavesOnceItsOperationLetsItGo`
- `TestTheRestOfAComponentGoesWithoutAnotherOperation`
- `TestAComponentThatIsBackStays`
- `TestAComponentThatLeavesAgainHasAnotherOperation`
- `TestNothingWaitsWhereOperationsAreOff`
- `TestWhichCompositionWaitsBeforeItLeaves`
- `TestACompositionThatIsBackStays`

**`pkg/controller/core.oam.dev/v1beta1/application/migration_rollout_test.go`**

- waits for the Operation, and then has the new type
- is applied when the step says, and again only when it is asked to
- tells the step why it is not healthy
- tells the step why it cannot be applied
- lets go of the old type's, and goes on collecting the new type's
- is left as a failed one left it, until it is put back
- goes on without a failed one that somebody skips
- is put back after a failure that came once the new type was applied
- ends an Operation it no longer wants before it puts anything back
- is not kept from drifting while the Operation has hold of it
- is not collected under an Operation the workflow no longer waits for

**`pkg/controller/core.oam.dev/v1beta1/application/migration_test.go`**

- `TestWhichChangeOfTypeIsMigrated`
- `TestAMigrationStartsWhereTheRolloutIs`
- `TestAComponentWaitsUntilItsMigrationSucceeded`
- `TestAComponentIsAppliedOnceItsMigrationIsSkipped`
- `TestAStartedMigrationOutlivesItsTemplate`
- `TestAStartedMigrationOutlivesWhatItReplaced`
- `TestWhatItHadIsReadPastTheCache`
- `TestAnUnwantedMigrationIsEnded`
- `TestAWorkflowThatIsDoneEndsWhatItNoLongerWaitsFor`
- `TestAnOperationOfThatNameIsNotTakenForIt`
- `TestMigrationsAreLookedForInARolloutOnly`
- `TestWhatWakesAnApplicationThatWaits`
- `TestWhatIsLeftOver`
- `TestLeftoversAreCollectedWhereOperationsAreOff`
- `TestAStepThatStartsOrEndsWakesTheRollout`
- `TestAPolicyDoesNotSayWhoChangedAType`

**`pkg/controller/core.oam.dev/v1beta1/application/part_migration_rollout_test.go`**

- `TestWhoLedToAPartsMigration`
- waits for the Operation, which applies it, and then has the new type
- is previewed as it is once it has been migrated
- keeps what the old type made where the template says so
- tells the step why it is not healthy
- is left as a failed one left it, and goes on once that is skipped
- is applied again by the step of a restarted Operation
- is put back before it is applied, once the Operation has ended
- is put back after it is applied, and takes up what it was
- is not kept from drifting while the Operation has hold of it
- gives way to the migration of its whole component
- goes with its component once the Operation has ended

**`pkg/controller/core.oam.dev/v1beta1/application/part_removal_rollout_test.go`**

- carries on without the part, which stays until the Operation has run
- is not kept from drifting while it waits
- keeps the part where the Operation failed, until that is skipped
- keeps a part that is put back, once the Operation has ended
- runs them one after another when the component goes
- runs them when the Application is deleted
- drops it at once where there is no template for it
- says so beforehand, and starts nothing

**`pkg/controller/core.oam.dev/v1beta1/application/pause_test.go`**

- `TestWhatIsPausedIsReadPastTheCache`
- `TestARefreshLeavesWhatIsPaused`
- `TestTheApplicationSaysWhatIsPaused`
- `TestAnApplicationWakesWhenItsTargetIsPausedAndLetGo`
- `TestNothingAppliesWhatIsPausedOnceItIsDeployed`

**`pkg/controller/core.oam.dev/v1beta1/application/removal_test.go`**

- waits for its Operation, and nothing of it goes before
- is not held again once it was let go
- says why it is held where no Operation could be made
- goes at once where no template is for it

**`pkg/controller/tenancy/removal_test.go`**

- `TestARemovalWaitsForItsOperation`
- `TestAFailedRemovalIsRestartedThroughWhatIsRemoved`

**`pkg/controller/tenancy/upgrade_test.go`**

- `TestATenantStaysOnItsVersionUntilItsOperationSaysGo`
- `TestASkippedUpgradeGoesOn`
- `TestWhatHoldsNoTenant`
- `TestThePlatformsTenantIsNotHeld`
- `TestANewerVersionTakesOverAnUpgradeThatWaits`
- `TestANewerVersionWaitsForAnUpgradeThatWent`
- `TestAnUpgradeThatIsTakenBackEnds`
- `TestATenantThatWentBackIsHeldAgain`
- `TestTheTenantAboveMovesFirst`
- `TestTheTenantAboveMovesFirstWhicheverIsLookedAtFirst`
- `TestATenantAboveThatStaysIsNotWaitedFor`
- `TestATenantAboveThatIsThereIsNotWaitedFor`
- `TestATenantAboveThatIsHeldIsWaitedForWithoutItsTemplate`
- `TestATenantThatIsDeletedIsNotUpgraded`
- `TestAVersionThatIsGoneIsNotMovedFrom`
- `TestTwoTemplatesForOneUpgradeHoldIt`
- `TestAFailedUpgradeIsRestartedThroughItsTenant`
- `TestAnUpgradeSaysWhoMovedItsTenant`

**`pkg/controller/clusterblueprint/removal_test.go`**

- `TestARemovalHoldsTheClusterAndItsPlanes`
- `TestARemovalHoldsAClusterThatIsDetached`
- `TestWhatARemovalWaitsForBeforeItsOperation`
- `TestARemovalNothingHolds`
- `TestWhichClustersHaveTheRemovalFinalizer`
- `TestARemovalTwoTemplatesAreFor`
- `TestWhichClusterAnOperationChanges`

**`pkg/controller/clusterblueprint/upgrade_test.go`**

- `TestAnUpgradeStaysOnItsVersionUntilItsOperationLetsItGo`
- `TestAnUpgradeThatNothingHolds`
- `TestAnUpgradeTakenBack`
- `TestAClusterThatIsDeletedIsNotUpgraded`
- `TestARolloutHoldsItsOwnClusters`
- `TestARolloutThatIsOverEndsWhatItStarted`

**`pkg/controller/clusterrollout/operations_test.go`**

- `TestAClusterIsMovedOnceWhatItsPoolRunsBeforeIsOver`
- `TestAClusterIsDoneOnceWhatItsPoolRunsAfterIsOver`
- `TestWhatFailsAfterAnUpdateIsUndoneWithNothingRun`
- `TestAClusterIsMovedOnceItsUpgradesOperationLetsItGo`
- `TestAnUpgradesOperationThatFailsIsAClusterThatDid`
- `TestAnUpgradeNobodyCanRun`
- `TestAnUpgradesOperationWithOperationsOff`
- `TestWhatAPoolRunsBeforeAnUpgradeGoesFirst`
- `TestAClusterThatNeverMovedHasNothingToRunAfter`
- `TestEachRolloutRunsWhatAPoolHasBefore`

**`pkg/auth/stepuser_test.go`**

- `TestAStepsRequestToAJoinedClusterIsAskedAbout`
- `TestTheClusterAskedAboutIsNotTheContexts`
- `TestARefusalReadsAsTheAPIServers`
- `TestARefusalSaysWhoTheStepActsAs`

**`pkg/tenancy/going_test.go`**

- `TestGoing`

**`pkg/crate/operations_test.go`**

- `TestParseCrateReadsALinesOperations`
- `TestParseCrateRefusesATemplateInTheWrongPlace`
- `TestDecideNarrowsOperations`
- `TestKeepInstalledKeepsADroppedLinesOperations`

**`pkg/crate/service/render_operations_test.go`**

- `TestRenderApplicationInstallsOperationsAfterTheirDefinitions`
- `TestRenderApplicationWithNoOperationsHasNoSuchTier`
- `TestRenderApplicationPutsOperationsOnTheHubWhenPartitioned`
- `TestRenderCrateKeepsADroppedLinesOperations`
- `TestRenderApplicationInstallsADispatchedTemplateFirst`
- `TestRenderApplicationRefusesOperationsThatDispatchEachOther`
- `TestRenderApplicationNamesAnOperationItCannotRead`

**`pkg/access/roles/operations_test.go`**

- `TestApproveRoles`
- `TestOperationRoles`

**`pkg/apiserver/views/operationreviews_test.go`**

- `TestAnOperationReviewSaysWhatSomebodyMayAsk`

**`pkg/apiserver/views/operationtemplates_steps_test.go`**

- `TestATemplateSaysWhatRunsAtTheSameTime`
- `TestAStepSaysAllItWaitsFor`

**`pkg/apiserver/views/operationtemplates_test.go`**

- `TestOperationTemplatesAreThoseThePersonMayInvoke`
- `TestOneOperationTemplateIsDescribedInFull`

**`references/cli/addon_removal_test.go`**

- `TestDisableSaysWhatAnAddonWaitsFor`
- `TestUninstallWaitsForWhatAddonsRunFirst`
- `TestAddonStatusSaysWhatTheRemovalWaitsFor`

**`references/cli/addon_upgrade_test.go`**

- `TestEnableSaysWhatAnUpgradeWaitsFor`
- `TestAddonStatusSaysWhatTheUpgradeWaitsFor`

**`references/cli/cluster_pool_operation_test.go`**

- `TestWhatAPoolRunsIsShown`
- `TestAPoolIsHadToRunAnOperation`
- `TestAPoolIsCreatedWithOperations`
- `TestWhatAPoolRunsIsAskedFor`

**`references/cli/def_upgrade_flags_test.go`**

- `TestEnableAllUpgradePasses`

**`references/cli/delete_held_test.go`**

- `TestDeleteSaysWhatAnApplicationWaitsFor`

**`references/cli/leaving_test.go`**

- `TestStatusSaysWhatIsLeaving`
- `TestDryRunSaysWhatLeavesACluster`

**`references/cli/operation_history_test.go`**

- `TestOperationHistory`
- `TestOperationHistorySaysHowEachWent`
- `TestALongMessageIsCutInTheTableAlone`
- `TestOperationHistoryWithNothingToList`

**`references/cli/operation_place_test.go`**

- `TestAnOperationRunsOnClusters`
- `TestAnOperationOfAClusterHasItForItsTarget`
- `TestWhatDoesNotGoWithAPlaceIsRefused`
- `TestWhatMayBeRunOnAPlaceIsListed`
- `TestRenderSaysWhatARunOnAPoolIs`
- `TestARunOnClustersNamesTheRoleItNeeds`
- `TestARunLooksForTemplatesInTheRole`
- `TestARoleThatMayNotRunItSaysWhatIsMissing`
- `TestARefusedRunThatNoRoleHelpsSaysWhy`
- `TestAPersonPicksAnOperationAndFillsItIn`

**`references/cli/operation_run_test.go`**

- `TestListIsWhatMayBeRunAgainstTheTarget`
- `TestACratesOperationIsRunByItsReference`
- `TestListAsksTheHubsView`
- `TestRunCreatesWhatTheFlagsSay`
- `TestRunRefusesFlagsThatDoNotFit`
- `TestRenderCreatesNothing`
- `TestWhichClustersToRunIn`
- `TestFollowingAnOperationEndsWhenItIsOverOrWaitsForSomebody`
- `TestARemovalOrUpgradeIsNotRunByHand`
- `TestStatusNamesWhatIsRemoved`

**`references/cli/operation_status_test.go`**

- `TestATreeIsTheClustersTheirStepsAndWhatThoseStarted`
- `TestATreeGoesOnIntoAChildThatStartedOthers`
- `TestAStepSaysWhatItsChildrenDoNot`
- `TestALoopShowsThePassesToLookAt`
- `TestOneStepIsToldInFull`
- `TestClustersCountTheirChildren`
- `TestLogsAreOfTheStepAskedFor`
- `TestLogsAreFollowedUntilTheirStepIsOver`
- `TestLogsAreReadInTheClusterTheirPodIsIn`
- `TestLogsAreLookedForWhereTheStepSays`
- `TestASkippedOperationSaysWhoWentOnWithoutIt`
- `TestAnOperationSaysWhoDidWhatItIsFor`

**`references/cli/operation_test.go`**

- `TestOperationCommandsRegisterEnvFlag`
- `TestAnOperationsStatusIsToldByCluster`
- `TestGetOperationByName`
- `TestPollOperationUntilSuspendedAlreadyDone`
- `TestRestartingOnlyTakesAStep`
- `TestAskOperationReportsARefusal`
- `TestAForcedRestartIsConfirmedWithKubeVelasReason`
- `TestAForcedRestartIsConfirmedWithoutATrialRunWhereTheHubSays`
- `TestAnOperationsStatusNamesWhoWasInARole`

**`references/cli/tenancy_removal_test.go`**

- `TestRestartUpgrade`
- `TestRestartRemoval`

### A part inside a composition

The engine against a fake `Migrations`, then the rollout, the webhooks and the Operation's controller against a real API server:

**`pkg/composition/migrate_test.go`**

- `TestAPartIsLeftAloneUntilItsMigrationAppliesIt`
- `TestAPartIsMadeBesideWhatItWasAndReadOnceItsMigrationIsOver`
- `TestASkippedMigrationAppliesThePartAtOnce`
- `TestAMigrationIsToldWhyItsPartIsNotHealthy`
- `TestAPartPutBackBeforeItIsAppliedIsAsItWas`
- `TestAPartPutBackAfterItIsAppliedTakesUpWhatItWas`
- `TestAPartChangedAgainBeforeItIsAppliedStartsOver`
- `TestAPartChangedToAThirdTypeHalfWayIsHeld`
- `TestAPartWithNoWayToItsNewTypeIsHeld`
- `TestAPartWithTwoWaysToItsNewTypeSaysSo`
- `TestAPartTakenOutGoesOnceItsMigrationHasEnded`
- `TestAMigrationCutShortWhileItSwitchesGoesOn`
- `TestAPartOfAPartIsMigratedAsTheOutermostThatChanged`
- `TestAComponentChangesTypeOnceItsPartsMigrationsHaveEnded`
- `TestAHubOnlyPartIsMigratedOnceEveryPlacementAsks`
- `TestAHubOnlyPartIsPutBackOnceEveryPlacementAsks`
- `TestAPlanShowsAMigratedPartAsItWillBe`

**`pkg/composition/retyped_test.go`**

- `TestAPartOfAnotherTypeIsHeldAsItIs`
- `TestAHeldPartGoesAsTheTypeItIs`
- `TestAPartMayBeOfAnotherVersionOrHaveMadeNothing`
- `TestAHeldPartWhoseDefinitionIsGoneSaysBoth`
- `TestAHubOnlyPartOfAnotherTypeIsHeldForEveryPlacement`
- `TestAPlanSaysThatAPartIsHeld`
- `TestAHubOnlyPartOfAnotherTypeIsReplacedWithTheComponents`
- `TestAReplacedHubOnlyPartComesBackWithItsType`
- `TestAPlanShowsThatAHubOnlyPartIsReplaced`
- `TestAHubOnlyPartIsReplacedOnceNobodyHasTheOldType`
- `TestAHeldHubOnlyPartIsNotDeletedWithAPlacement`
- `TestAHeldPartRunsTheDefinitionItWasMadeWith`

**`pkg/controller/core.oam.dev/v1beta1/application/part_migration_rollout_test.go`**

- `TestWhoLedToAPartsMigration`
- waits for the Operation, which applies it, and then has the new type
- is previewed as it is once it has been migrated
- keeps what the old type made where the template says so
- tells the step why it is not healthy
- is left as a failed one left it, and goes on once that is skipped
- is applied again by the step of a restarted Operation
- is put back before it is applied, once the Operation has ended
- is put back after it is applied, and takes up what it was
- is not kept from drifting while the Operation has hold of it
- gives way to the migration of its whole component
- goes with its component once the Operation has ended

**`pkg/controller/core.oam.dev/v2alpha1/operation/part_migration_test.go`**

- `TestAPartsMigrationReadsThePart`
- `TestAPartsMigrationNobodyWantsAnyMoreRunsNoStep`
- `TestAHubPartsMigrationRunsAtTheHub`

Against a hub with a joined cluster, and an API outside both that logs what it is asked, each of these was run by hand:

| Case | What the API was asked |
|---|---|
| A part migrated in both clusters | the new one made and then the old one deleted, in each |
| Put back before the switch | nothing |
| Put back after it | the old one put again, and the new one deleted |
| A step fails after it, then a restart | the old one deleted only once the restart had succeeded |
| Skipped | the new one made, the old one deleted, and no step run |
| Staging, then production | production's Operation starts once staging's is over |
| Two parts, the second of which reads the first | the second's Operation starts once the first's is over |
| A part at the hub, asked for by two clusters | one Operation, and one of each call |
| The Application deleted after the switch | both deleted, and the Application went |
| No template | held, and put back or renamed as the message says |

### In VelaUX

The server's run against a fake hub and a store in memory. The screens' run in Node with no browser, on the rules themselves or on the markup a component gives: `yarn test:ui`.

**`pkg/server/domain/service/addon_removal_test.go`**

- `TestAddonStatusSaysHowItsRemovalStands`
- `TestAddonStatusSaysWhatRunsBeforeItsRemoval`
- `TestAddonsBeingRemovedAreListedApart`

**`pkg/server/domain/service/addon_upgrade_held_test.go`**

- `TestAddonStatusSaysHowItsUpgradeStands`
- `TestAnUpgradeNothingHoldsIsNotOneThatWaits`
- `TestAnAddonSaysWhatRunsBeforeItsUpgrade`
- `TestCancelAnAddonsUpgrade`
- `TestAnAdministratorSeesToTheUpgradeOfAnAddon`
- `TestTheUpgradeOfAnAddonIsInNoEnvironment`

**`pkg/server/domain/service/addon_upgrade_test.go`**

- `TestAnUpgradeToAcknowledgeIsReportedAsData`
- `TestAnEnableThatNeedsAcknowledgingSaysSoInVelaUXTerms`

**`pkg/server/domain/service/application_removal_test.go`**

- `TestAnApplicationsStatusSaysWhatRunsBeforeItsRemovalAndHowThatStands`
- `TestTheOperationThatRemovesAnApplicationIsInItsEnvironment`

**`pkg/server/domain/service/operation_access_test.go`**

- `TestSomebodyWhoMayGrantsAccess`
- `TestAPlatformAdminGrantsAsAnAdmin`
- `TestAProjectsAccessGrantsNothing`
- `TestNobodyGrantsOverWhatTheyMayNotSee`
- `TestADeveloperIsGivenTheYAMLAlone`
- `TestVelaUXNeverGrantsWithItsOwnAccess`
- `TestRulesThatAreThereStay`
- `TestCovered`
- `TestWhatVelaUXDidNotMakeIsLeftAlone`
- `TestAGrantIsOfWhatThePersonSaw`
- `TestTemplatesThatAreNotForVelaUXToSetUp`
- `TestKubeVelaHasTheLastWordOnAGrant`
- `TestHowFarAGrantHasGot`
- `TestAccessApplicationName`

**`pkg/server/domain/service/operation_cluster_test.go`**

- `TestOperationsOnClusters`
- `TestAnOperationIsNotShownToWhoMayNotSeeAllItsClusters`
- `TestActingOnAnOperationOnClustersTakesOperateOnEach`
- `TestAPoolsOperationIsSkippedOnlyWhileItsClusterWaits`
- `TestTheOperationsOfferedOnClusters`
- `TestRunOnClusters`
- `TestARemovalIsActedOnFromItsClusterByWhoMayOperateOnIt`
- `TestAClustersUpgradeIsDroppedOnceItGoesElsewhere`

**`pkg/server/domain/service/operation_logs_test.go`**

- `TestOperationStepLogs`
- `TestOnlyTheLastLinesOfALogAreKept`

**`pkg/server/domain/service/operation_removal_test.go`**

- `TestListRemovals`
- `TestARemovalIsInNoEnvironment`
- `TestDetailRemoval`
- `TestSkipARemoval`
- `TestAMigrationIsSkippedByWhoMaySkip`
- `TestRestartRemoval`
- `TestMayOpenARemoval`
- `TestAnAdministratorSeesToTheRemovalOfAnAddon`
- `TestAnAdministratorApprovesNothingByTheirRole`
- `TestAnAdministratorWhoReadsATenantsRemovalMayNotRestartIt`
- `TestAnAdministratorReadsTheRemovalOfAClusterThatHasGone`
- `TestAnAdministratorOnlyReadsTheRemovalOfACluster`
- `TestTheOperationThatUpgradesATenant`
- `TestRestartUpgrade`
- `TestWhatWaitsForApprovalHasNotGone`

**`pkg/server/domain/service/operation_run_test.go`**

- `TestListOperationTemplates`
- `TestOperationTemplatesOfAnEnvironmentThatGivesNone`
- `TestDetailOperationTemplate`
- `TestRunOperation`
- `TestCheckOperation`

**`pkg/server/domain/service/operation_test.go`**

- `TestListOperations`
- `TestTheDefinitionsAnOperationKeepsAreNotSent`
- `TestAListedOperationSaysWhereItIs`
- `TestAnUnreadableEnvironmentHidesNoOther`
- `TestOperationsAreReadAsThePerson`
- `TestWhatAPersonMayDo`
- `TestDetailOperation`
- `TestAMigrationItsApplicationHasDropped`
- `TestAnOperationsLoops`
- `TestAnActionIsAskedForAsThePerson`
- `TestCheckRestart`
- `TestCausesOf`

In `packages/velaux-ui/src/pages/Operations/_test/`:

- `access.test.ts`: says each rule in words; tells who gets what and where, and that who may run it stays the same; tells which rules are new to the other namespaces, and which are there for other Operations; is a button only for somebody who may, and the YAML with why not for everybody else; says how far it has got once granted; is not offered where the template has no account of its own
- `applicationRemoval.test.ts`: says beforehand what runs first, and what becomes of the application if that fails; leads to its Operation, in its own environment; says what it waits for, and nothing once it goes; is in its environment, and an addon or a Tenant is in none; stays readable once its application has gone; says that everything still runs, and offers to restart or skip it
- `cluster.test.ts`: that upgrades it says what it is for, and that the cluster stays; that upgrades it says when nothing waits for it; that removes it says that the cluster is as it was; is among all Operations once the cluster has gone
- `componentRemoval.test.ts`: names each component once, with the clusters it leaves and what runs first; says nothing of an Operation where none runs, and nothing at all where nothing goes; says why a component waits where KubeVela can tell no template to run; names only what waits when all of the application goes; says that its Operation failed, that it is still up, and leads there; says what it waits for, in each cluster by itself; names the namespace only where it leaves more than one of a cluster; has no Operation to open where none could be started; is still up on the page of its Operation, which says why it runs
- `fold.test.ts`: are under it, however deep, in the order of the list; have a row of their own where it is not in the list; are not under one of the same name elsewhere, or that only shares the name of what started them; are counted with the worst of them, those further down too; stand by themselves where a filter asks only for them, and stay with all the others under one it asks for; are folded until it is opened; are told of on its row
- `held.test.ts`: is nothing while a step runs; points to the Operation that started it, where only that can run it again; is ${name}; is nothing while it runs, or once it is over and fine; is nothing of an approval once the run is over; links to the Operation it is behind; says which type a failed migration still runs as; says what waits, whether it failed or was ended; says so where nothing waits any more; was skipped by somebody; says what skipping it comes to; is in words to them where it is about them; is KubeVela's word otherwise, and nothing where they may; are those it may be asked to do; keep showing what was asked until KubeVela has done it, and leave the rest be
- `list.test.ts`: needs you only for what you may let go on; is filtered by status and environment; names the environments it could not read, and still shows the rest; says where each is, or that it cannot; shows a card for each cluster, before it starts too; links to the Operation it is part of; tells who did what, the latest first; says the same of one that is gone and one not allowed, and why any other read failed; the history of an Operation names the people who acted in a role
- `migration.test.ts`: is each cluster that is part way through it, once; has the worst of its clusters on the row, and nothing where no type changes; is by the types it moves between, each with its Operation; says what may be done only where it failed; names the Operation where its page is not to be had
- `model.test.ts`: reads as its phase, or as what holds it; may still change until it is over and nothing is asked of it; stands on its own in each cluster; is under its application where it has one; is the step, or what the pass repeats; believes the loop that ran the pass over its name; are in their two largest units; are the reader's own, dated where not today; worstImpact is the strongest, Safe where none is named; person reads KubeVela's own account as KubeVela; asker names whoever is behind a role, and never takes a role for KubeVela
- `offers.test.ts`: is one choice for each Operation and target, with the environments it may be run in; is grouped with the whole application first, and searched by name, description and component; is no action on a component nothing may be run on; names the environments that could not be read; is as many approvals as the template asks for, or at most what its rules may; is said in the list; is shown in the plan before the step it holds, a step of a group included; says which steps run at the same time, and what the others wait for; shortens a duration without changing it; is another run on the same target, as a link, and whatever else KubeVela warns of; leaves out what is left to KubeVela; has the parameters, clusters and retention that are picked; opens with the defaults, and knows what is still to be filled in; is where KubeVela would run it, until somebody picks; is never everywhere because nothing is ticked; is chosen by the labels KubeVela shows, and only for a label a cluster has; offers no labels where none are shown, and names still; is what KubeVela says, but not of parameters still to be filled in; is said once where running it was refused for the same; lists what its account may not do; warns of the steps that can not be undone
- `pauses.test.ts`: is a component or all of it, where, and for which Operation; is nothing without the condition; is said on its page, with a link to the Operation; says so before it is run
- `place.test.ts`: has a page under a cluster, a pool and shared infrastructure; tells an application from what is on clusters; is a trigger of a plane, on a cluster or on shared infrastructure; is the person where one did, whatever the labels say; is offered once each to filter by; has the pool it was run on; is the person and the role; is the person or KubeVela where there is no role; is what the filter offers
- `removal.test.ts`: is in no environment, at an address of its own; says of an addon what is true of one; is listed with what it removes, and no environment to filter by; says nothing was taken down where it failed or was cancelled before that; does not say so once the Tenant has gone; names the steps that are left out; leaves out a step its own condition did, but not one a failure stopped; does not name the change itself among them; says a migration has moved already where a later step failed; names the clusters where a step is left out of only some; is offered for a failed or cancelled migration that something waits for; is kept on the page, with who did it; is said once in the history, and is the timeout’s where nobody did it
- `restarts.test.ts`: is from the item that failed; is only what failed, where Operations it started did; is everything, for a run that finished; is the steps that were reached, by their titles; is an item of a loop, and the step of it where it has several; is a step of a group; is a cluster, once a run in several is over; names the item it was for as the steps do; is approved by somebody else only where the run needs approving; KubeVela's word on a run is a sentence that leaves names as they are; stops one it refuses, and one that is not agreed to; is told by step where the step can not run alone; is told by cluster and step where it needs force, with the box to go ahead; is KubeVela's sentence where it gives no causes, or one not known here
- `steps.test.ts`: show how each stands, and those not reached; say so before the template is read; name what the run is held at; say why a cluster was not run, once; that run at once say what each waits for; of a group sit under it, open while one of them runs; have the Operations they started under them, each a link; counts its items on its row, and shows first what needs looking at; is closed once over; is searched and shown ten at a time when it is long; says its items are not known before it starts; has the message of its failure on top, and its passes numbered where its items are gone; over a group opens each item to its own steps; shows the Operations a pass started under its item; are found by name as they are listed, for the graph to show the same; show why it was skipped, and each attempt; are offered where the step has any in that cluster; say which container each is of, and why one could not be read; link to a web address only
- `upgrade.test.ts`: says what it is for, and is in no environment; says the addon stays where it is, where it failed or was cancelled before the upgrade; does not say so once the addon has moved; says that nothing waits for one that was dropped; is skipped with what that leaves out; can be a Tenant that moves to a later version of its blueprint
