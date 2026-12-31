# KEP-2.15 tests

What proves the prototype, at commit `bc007a88d` of `feat/cluster-operations`. A test's name says the behaviour it covers.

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

**`references/cli/operation_test.go`**

- `TestOperationCommandsRegisterEnvFlag`
- `TestAnOperationsStatusIsToldByCluster`
- `TestGetOperationByName`
- `TestPollOperationUntilSuspendedAlreadyDone`
- `TestRestartingOnlyTakesAStep`
- `TestAskOperationReportsARefusal`
- `TestAForcedRestartIsConfirmedWithKubeVelasReason`
- `TestAnOperationsStatusNamesWhoWasInARole`

**`references/cli/tenancy_removal_test.go`**

- `TestRestartUpgrade`
- `TestRestartRemoval`
