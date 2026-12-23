package opencode

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/soulcodex/chameleon/internal/application/apply"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

var (
	errMissingRenderedConfig      = errors.New("rendered OpenCode configuration is missing")
	errUnsupportedIntegrationMode = errors.New("unsupported OpenCode integration mode")
)

// Planner resolves a selected configuration root and plans target reconciliation read-only.
type Planner struct {
	store      ReadStore
	renderer   *Renderer
	reconciler *configReconciler
	cwd        string
}

// NewPlanner constructs the OpenCode target planner from finite read and render capabilities.
func NewPlanner(store ReadStore, renderer *Renderer, cwd string) *Planner {
	return &Planner{store: store, renderer: renderer, reconciler: newConfigReconciler(), cwd: cwd}
}

// PlanTarget resolves the selected target and plans all read-only work before any commit.
func (p *Planner) PlanTarget(ctx context.Context, input apply.TargetPlanInput) (apply.TargetPlan, error) {
	if err := ctx.Err(); err != nil {
		return apply.TargetPlan{}, err
	}
	targetRoot, err := resolveTarget(p.cwd, input.Target)
	if err != nil {
		return apply.TargetPlan{}, err
	}
	state, err := p.store.InspectSelectedTarget(ctx, targetRoot)
	if err != nil {
		return apply.TargetPlan{}, err
	}
	sourceRoot := filepath.Clean(input.Render.HarnessRoot)
	mode := input.Render.Manifest.Integration.Mode
	if !mode.Valid() {
		return apply.TargetPlan{}, errUnsupportedIntegrationMode
	}
	preflight := make([]diagnostic.Diagnostic, 0)
	if state.Symlink || state.Exists && !state.Directory || state.ParentConflict {
		preflight = append(preflight, pathConflictFinding(""))
	}
	preflight = append(preflight, overlapFindings(sourceRoot, targetRoot)...)
	if len(preflight) > 0 {
		return apply.TargetPlan{Findings: preflight}, nil
	}
	input.Render.OutputRoot = targetRoot
	rendered, config, err := p.renderer.render(input.Render)
	if err != nil {
		return apply.TargetPlan{}, err
	}
	if renderErrors := diagnostic.Errors(rendered.Findings); len(renderErrors) > 0 {
		return apply.TargetPlan{Findings: renderErrors}, nil
	}
	if config == nil {
		return apply.TargetPlan{}, errMissingRenderedConfig
	}
	layout, err := layoutFromRendered(rendered, config)
	if err != nil {
		return apply.TargetPlan{}, err
	}
	desired := desiredApplyFrom(layout, config, input.Render, input.SelectedProfile)
	identity := identitySHA256(sourceRoot, filepath.Clean(targetRoot))
	stateFolder := input.Render.Manifest.Locations.State
	receiptRead, err := readReceipt(ctx, p.store, sourceRoot, stateFolder, identity)
	if err != nil {
		return apply.TargetPlan{}, err
	}
	receipt, receiptFindings, err := loadReceipt(receiptRead, identity)
	if err != nil {
		return apply.TargetPlan{}, err
	}
	if len(receiptFindings) > 0 {
		return apply.TargetPlan{Findings: receiptFindings}, nil
	}
	if receipt != nil {
		skipFiles, skipDirs := receiptPaths(*receipt)
		desired.SkipFiles = append(desired.SkipFiles, skipFiles...)
		desired.SkipDirs = append(desired.SkipDirs, skipDirs...)
	}
	return p.planPreparedTarget(ctx, targetPlanState{
		targetRoot:  targetRoot,
		sourceRoot:  sourceRoot,
		state:       state,
		stateFolder: stateFolder,
		layout:      layout,
		desired:     desired,
		config:      config,
		mode:        mode,
		identity:    identity,
		receiptRead: receiptRead,
		receipt:     receipt,
	})
}

type targetPlanState struct {
	targetRoot  string
	sourceRoot  string
	state       source.TargetRootState
	stateFolder harness.Folder
	layout      desiredLayout
	desired     desiredApply
	config      *renderedConfig
	mode        harness.IntegrationMode
	identity    string
	receiptRead receiptState
	receipt     *ownershipReceipt
}

func (p *Planner) planPreparedTarget(
	ctx context.Context,
	input targetPlanState,
) (apply.TargetPlan, error) {
	findings := make([]diagnostic.Diagnostic, 0)
	sourceReader, err := p.store.OpenConfinedRoot(ctx, input.sourceRoot)
	if err != nil {
		return apply.TargetPlan{}, err
	}
	defer func() { _ = sourceReader.Close() }()
	var reader source.RootReader
	if input.state.Exists {
		opened, err := p.store.OpenConfinedRoot(ctx, input.targetRoot)
		if err != nil {
			return apply.TargetPlan{}, err
		}
		reader = opened
		defer func() { _ = reader.Close() }()
	}
	verified := verifiedOwnership{TargetFiles: make(map[string]change.Snapshot), Backing: newBackingObservation()}
	if input.receipt != nil {
		if !input.state.Exists {
			findings = append(findings, missingTargetFindings(*input.receipt)...)
		} else {
			result, err := verifyReceiptOwnership(ctx, reader, sourceReader,
				input.sourceRoot, input.stateFolder, input.identity, *input.receipt)
			if err != nil {
				return apply.TargetPlan{}, err
			}
			verified = result
			findings = append(findings, result.Findings...)
		}
	}
	if reader != nil {
		desiredFiles := make([]string, 0, len(input.layout.Files))
		for _, file := range input.layout.Files {
			desiredFiles = append(desiredFiles, file.Path)
		}
		links := expectedReceiptLinks(input.receipt, input.sourceRoot, input.stateFolder, input.identity)
		pathFindings, err := validateApplyPaths(ctx, reader, input.receipt, desiredFiles, input.layout.OwnedDirs, links)
		if err != nil {
			return apply.TargetPlan{}, err
		}
		findings = append(findings, pathFindings...)
	}
	findings = dedupeFindings(findings)
	if diagnostic.HasErrors(findings) {
		return apply.TargetPlan{Findings: findings}, nil
	}
	sourcePlan, sourceFindings, err := planSourcePayload(ctx, sourceReader, input.stateFolder,
		input.identity, input.mode, input.layout, input.receipt, verified.Backing)
	if err != nil {
		return apply.TargetPlan{}, err
	}
	findings = append(findings, sourceFindings...)
	if diagnostic.HasErrors(findings) {
		return apply.TargetPlan{Findings: dedupeFindings(findings)}, nil
	}
	var configResult reconcileResult
	if reader != nil || input.receipt == nil {
		result, adapterFindings, err := p.reconciler.reconcile(ctx, reconcileInput{
			TargetRoot:       input.targetRoot,
			Reader:           reader,
			ownershipReceipt: input.receipt,
			Desired:          input.desired,
			DefaultConfig:    input.config.Data,
		})
		if err != nil {
			return apply.TargetPlan{}, err
		}
		configResult = result
		findings = append(findings, adapterFindings...)
	}
	if diagnostic.HasErrors(findings) {
		return apply.TargetPlan{Findings: dedupeFindings(findings)}, nil
	}
	targetActions, planFindings, err := buildTargetActions(ctx, input.layout, input.state, reader,
		input.mode, input.receipt, verified.TargetFiles, input.sourceRoot,
		input.stateFolder, input.identity, configResult)
	if err != nil {
		return apply.TargetPlan{}, err
	}
	if diagnostic.HasErrors(planFindings) {
		return apply.TargetPlan{Findings: planFindings}, nil
	}
	findings = append(findings, planFindings...)
	replacement := buildOwnershipReceipt(input.layout, input.desired, input.receipt, input.mode,
		input.identity, sourcePlan.BackingDirs, configResult)
	receiptAction, err := encodeReceiptAction(input.receiptRead, input.stateFolder,
		input.identity, input.receipt, replacement)
	if err != nil {
		return apply.TargetPlan{}, err
	}
	finalActions := make([]change.Action, 0, len(sourcePlan.FinalRemovals)+1)
	finalActions = append(finalActions, sourcePlan.FinalRemovals...)
	if receiptAction != nil {
		finalActions = append(finalActions, *receiptAction)
	}
	return apply.TargetPlan{
		Root: change.RootPlan{
			Path:               filepath.Clean(input.targetRoot),
			MissingDirectories: append([]string(nil), input.state.MissingDirectories...),
		},
		SourceActions: sourcePlan.SourceActions,
		TargetActions: targetActions,
		FinalActions:  finalActions,
		Findings:      findings,
	}, nil
}

func loadReceipt(
	receiptRead receiptState,
	identity string,
) (*ownershipReceipt, []diagnostic.Diagnostic, error) {
	if receiptRead.InvalidPath {
		return nil, []diagnostic.Diagnostic{diagnostic.NewError(
			codeReceiptInvalid, receiptRead.Path, diagnostic.Position{},
			messagePathConflict, fixPathConflict,
		)}, nil
	}
	if !receiptRead.snapshot.Exists {
		return nil, nil, nil
	}
	if !receiptRead.snapshot.Regular {
		return nil, []diagnostic.Diagnostic{diagnostic.NewError(
			codeReceiptInvalid, receiptRead.Path, diagnostic.Position{},
			messageReceiptInvalid, fixReceiptInspect,
		)}, nil
	}
	decoded, findings := decodeReceipt(receiptRead.snapshot.Data, receiptRead.Path)
	if len(findings) > 0 {
		return nil, findings, nil
	}
	if decoded.IdentitySHA256 != identity {
		return nil, []diagnostic.Diagnostic{diagnostic.NewError(
			codeReceiptMismatch, receiptRead.Path, diagnostic.Position{},
			messageReceiptMismatch, fixReceiptInspect,
		)}, nil
	}
	return &decoded, nil, nil
}
