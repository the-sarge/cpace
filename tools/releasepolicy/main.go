package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type finding struct {
	path string
	msg  string
}

func main() {
	repoRoot := flag.String("repo-root", "../..", "repository root")
	flag.Parse()

	findings, err := checkRepo(*repoRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release policy checker failed: %v\n", err)
		os.Exit(2)
	}
	if len(findings) > 0 {
		sortFindings(findings)
		for _, f := range findings {
			fmt.Fprintf(os.Stderr, "%s: %s\n", f.path, f.msg)
		}
		os.Exit(1)
	}
	fmt.Println("release policy checker passed")
}

func checkRepo(repoRoot string) ([]finding, error) {
	policy := newAcceptedReleasePolicy()
	workflowPath := filepath.Join(repoRoot, ".github", "workflows", "release.yml")
	workflow, err := loadYAML(workflowPath)
	if err != nil {
		return nil, err
	}
	var findings []finding
	findings = append(findings, checkWorkflowAgainstPolicy(".github/workflows/release.yml", workflow, policy)...)
	gosecFindings, err := checkGosecTaskPolicy(repoRoot)
	if err != nil {
		return nil, err
	}
	findings = append(findings, gosecFindings...)
	golangciFindings, err := checkGolangciTaskPolicy(repoRoot)
	if err != nil {
		return nil, err
	}
	findings = append(findings, golangciFindings...)
	sastFindings, err := checkScanWorkflowTaskRouting(repoRoot, "sast-gate.yml", "sast-gate", "sast", acceptedSASTWorkflowCommand)
	if err != nil {
		return nil, err
	}
	findings = append(findings, sastFindings...)
	sastFindings, err = checkSASTFailurePolicy(repoRoot)
	if err != nil {
		return nil, err
	}
	findings = append(findings, sastFindings...)
	findings = append(findings, checkAllowedSigners(repoRoot, policy)...)
	findings = append(findings, checkRequiredScripts(repoRoot, policy)...)
	findings = append(findings, checkRequiredFiles(repoRoot, policy)...)
	findings = append(findings, checkRequiredConfigs(repoRoot, policy)...)
	return findings, nil
}

func loadYAML(path string) (*yaml.Node, error) {
	in, err := os.ReadFile(path) // #nosec G304 -- Reads the fixed workflow beneath the operator-selected local repository root.
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(in, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(doc.Content) != 1 {
		return nil, fmt.Errorf("%s: expected one YAML document", path)
	}
	return doc.Content[0], nil
}

func checkWorkflowAgainstPolicy(path string, root *yaml.Node, policy releasePolicy) []finding {
	c := checker{path: path, policy: policy}
	c.findings = append(c.findings, checkAcceptedReleasePolicyCatalogue(policy)...)
	// Report accepted policy catalogue defects before workflow drift so
	// maintainers fix the checker oracle before interpreting YAML findings.
	if len(c.findings) > 0 {
		return c.findings
	}
	c.checkDuplicateKeys("$", root)
	if len(c.findings) > 0 {
		return c.findings
	}
	c.checkRoot(root)
	c.checkTriggers(root)
	c.checkTopPermissions(root)
	jobs := mapping(root, "jobs")
	if jobs == nil {
		c.fail("jobs", "missing jobs")
		return c.findings
	}
	c.checkJobSet(jobs)
	c.checkAcceptedJobs(jobs)
	c.checkActionPins(jobs)
	c.checkCheckoutCredentials(jobs)
	c.checkNoRunExpressions(jobs)
	return c.findings
}

type checker struct {
	path     string
	policy   releasePolicy
	findings []finding
}

func (c *checker) fail(nodePath, msg string) {
	c.findings = append(c.findings, finding{path: c.path + ":" + nodePath, msg: msg})
}

func checkAcceptedReleasePolicyCatalogue(policy releasePolicy) []finding {
	const policyPath = "tools/releasepolicy/policy.go"
	var findings []finding
	seenConcepts := map[string]string{}
	for _, job := range policy.jobs {
		nodePath := policyPath + ":accepted-release-policy.jobs." + job.name
		if job.concept == "" {
			findings = append(findings, finding{path: nodePath, msg: "accepted release policy job must declare a policy concept"})
			continue
		}
		if prev, ok := seenConcepts[job.concept]; ok {
			findings = append(findings, finding{path: nodePath, msg: "policy concept duplicates job " + prev})
			continue
		}
		seenConcepts[job.concept] = job.name
	}
	seenConfigs := map[string]bool{}
	for _, config := range policy.requiredConfigs {
		nodePath := policyPath + ":accepted-release-policy.required-configs." + config.path
		if config.path == "" {
			findings = append(findings, finding{path: nodePath, msg: "accepted release policy required config path is empty"})
			continue
		}
		if seenConfigs[config.path] {
			findings = append(findings, finding{path: nodePath, msg: "accepted release policy required config path is duplicated"})
			continue
		}
		seenConfigs[config.path] = true
		if config.sourceName == "" {
			findings = append(findings, finding{path: nodePath, msg: "accepted release policy required config source name is empty"})
		}
	}
	return findings
}

func (c *checker) checkDuplicateKeys(nodePath string, n *yaml.Node) {
	if n == nil {
		return
	}
	switch n.Kind {
	case yaml.MappingNode:
		seen := map[string]bool{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			key := n.Content[i]
			value := n.Content[i+1]
			valuePath := yamlPath(nodePath, key.Value)
			if key.Kind == yaml.ScalarNode {
				if seen[key.Value] {
					c.fail(valuePath, "duplicate YAML key")
				}
				seen[key.Value] = true
			}
			c.checkDuplicateKeys(valuePath, value)
		}
	case yaml.SequenceNode:
		for idx, item := range n.Content {
			c.checkDuplicateKeys(fmt.Sprintf("%s[%d]", nodePath, idx), item)
		}
	}
}

func (c *checker) checkRoot(root *yaml.Node) {
	policy := c.policy
	if root.Kind != yaml.MappingNode {
		c.fail("$", "workflow must be a mapping")
	}
	if !sameStringSet(mapKeys(root), policy.rootKeys) {
		c.fail("$", "workflow root keys must exactly match the accepted release workflow")
	}
	expectExactScalar(c, "name", mapping(root, "name"), policy.workflowName)
	expectExactScalars(c, "env", mapping(root, "env"), policy.env)
	expectExactScalars(c, "concurrency", mapping(root, "concurrency"), policy.concurrency)
}

func (c *checker) checkTriggers(root *yaml.Node) {
	policy := c.policy
	on := mapping(root, "on")
	if on == nil {
		c.fail("on", "missing trigger block")
		return
	}
	if !sameStringSet(mapKeys(on), policy.triggerKeys) {
		c.fail("on", "trigger block must contain only push.tags v* and workflow_dispatch")
	}
	push := mapping(on, "push")
	if push == nil {
		c.fail("on.push", "missing push trigger")
	} else {
		if !sameStringSet(mapKeys(push), policy.pushKeys) {
			c.fail("on.push", "push trigger must contain only tags")
		}
		if !sameStringSet(seqStrings(mapping(push, "tags")), policy.pushTags) {
			c.fail("on.push.tags", "push trigger must contain only v* tags")
		}
	}
	if mapping(on, "workflow_dispatch") == nil {
		c.fail("on.workflow_dispatch", "missing workflow_dispatch trigger")
	}
}

func (c *checker) checkTopPermissions(root *yaml.Node) {
	policy := c.policy
	permissions := mapping(root, "permissions")
	if permissions == nil {
		c.fail("permissions", "missing top-level permissions")
		return
	}
	expectExactScalar(c, "permissions.contents", mapping(permissions, "contents"), policy.topPermission["contents"])
	for _, key := range mapKeys(permissions) {
		if _, ok := policy.topPermission[key]; !ok {
			c.fail("permissions."+key, "unexpected top-level permission")
		}
	}
}

func (c *checker) checkJobSet(jobs *yaml.Node) {
	want := c.policy.jobNames()
	for _, name := range want {
		if mapping(jobs, name) == nil {
			c.fail("jobs."+name, "missing required job")
		}
	}
	for _, name := range mapKeys(jobs) {
		if !contains(want, name) {
			c.fail("jobs."+name, "unexpected job in release workflow")
		}
	}
}

func (c *checker) checkAcceptedJobs(jobs *yaml.Node) {
	for _, policy := range c.policy.jobs {
		job := mapping(jobs, policy.name)
		if job == nil {
			continue
		}
		c.checkAcceptedJob("jobs."+policy.name, job, policy)
	}
}

func (c *checker) checkAcceptedJob(jobPath string, job *yaml.Node, policy releaseJobPolicy) {
	c.checkAcceptedJobEnvelope(jobPath, job, policy)
	c.checkAcceptedJobNeeds(jobPath, job, policy)
	c.checkAcceptedJobPermissions(jobPath, job, policy)
	c.checkAcceptedJobOutputs(jobPath, job, policy)
	c.checkAcceptedJobSteps(jobPath, job, policy)
}

func (c *checker) checkAcceptedJobEnvelope(jobPath string, job *yaml.Node, policy releaseJobPolicy) {
	expectOnlyKeys(c, jobPath, job, []string{"name", "if", "needs", "runs-on", "timeout-minutes", "permissions", "outputs", "steps"})
	expectExactScalar(c, jobPath+".name", mapping(job, "name"), policy.displayName)
	expectExactScalar(c, jobPath+".runs-on", mapping(job, "runs-on"), policy.runsOn)
	expectExactScalar(c, jobPath+".timeout-minutes", mapping(job, "timeout-minutes"), policy.timeoutMinutes)
	expectExactScalar(c, jobPath+".if", mapping(job, "if"), policy.ifCond)
}

func (c *checker) checkAcceptedJobNeeds(jobPath string, job *yaml.Node, policy releaseJobPolicy) {
	gotNeeds := needs(job)
	switch {
	case policy.needs == nil && mapping(job, "needs") != nil:
		c.fail(jobPath+".needs", "job must not declare needs")
	case !sameStringSet(gotNeeds, policy.needs):
		c.fail(jobPath+".needs", "needs must exactly match: "+strings.Join(policy.needs, ", "))
	}
}

func (c *checker) checkAcceptedJobPermissions(jobPath string, job *yaml.Node, policy releaseJobPolicy) {
	permissions := mapping(job, "permissions")
	if policy.permissions == nil {
		if permissions != nil {
			c.fail(jobPath+".permissions", "job must inherit top-level contents: read and must not declare permissions")
		}
	} else {
		expectExactScalars(c, jobPath+".permissions", permissions, policy.permissions)
	}
}

func (c *checker) checkAcceptedJobOutputs(jobPath string, job *yaml.Node, policy releaseJobPolicy) {
	outputs := mapping(job, "outputs")
	if policy.outputs == nil {
		if outputs != nil {
			c.fail(jobPath+".outputs", "job must not declare outputs")
		}
	} else {
		expectExactScalars(c, jobPath+".outputs", outputs, policy.outputs)
	}
}

func (c *checker) checkAcceptedJobSteps(jobPath string, job *yaml.Node, policy releaseJobPolicy) {
	jobSteps := steps(job)
	gotStepIdentities := make([]string, 0, len(jobSteps))
	for _, step := range jobSteps {
		gotStepIdentities = append(gotStepIdentities, stepIdentity(step))
	}
	wantStepIdentities := policy.stepIdentities()
	if !slices.Equal(gotStepIdentities, wantStepIdentities) {
		c.fail(jobPath+".steps", fmt.Sprintf("steps must exactly match accepted release policy: got %q, want %q", gotStepIdentities, wantStepIdentities))
		return
	}
	for idx, stepPolicy := range policy.steps {
		if idx >= len(jobSteps) {
			break
		}
		c.checkAcceptedStep(fmt.Sprintf("%s.steps[%d]", jobPath, idx), jobSteps[idx], stepPolicy)
	}
}

func (c *checker) checkAcceptedStep(stepPath string, step *yaml.Node, policy releaseStepPolicy) {
	expectOnlyKeys(c, stepPath, step, []string{"name", "id", "if", "uses", "run", "with", "env", "shell", "continue-on-error"})
	expectOptionalExactScalar(c, stepPath+".name", mapping(step, "name"), policy.name)
	expectOptionalExactScalar(c, stepPath+".id", mapping(step, "id"), policy.id)
	expectOptionalExactScalar(c, stepPath+".if", mapping(step, "if"), policy.ifCond)
	expectOptionalExactScalar(c, stepPath+".shell", mapping(step, "shell"), policy.shell)
	expectOptionalExactScalar(c, stepPath+".continue-on-error", mapping(step, "continue-on-error"), policy.continueOnError)

	usesNode := mapping(step, "uses")
	if policy.usesPrefix == "" {
		if usesNode != nil {
			c.fail(stepPath+".uses", "unexpected uses")
		}
	} else {
		uses, ok := scalarValue(usesNode)
		switch {
		case usesNode == nil:
			c.fail(stepPath+".uses", "uses must start with "+policy.usesPrefix)
		case !ok:
			c.fail(stepPath+".uses", "uses must be a scalar")
		case !strings.HasPrefix(uses, policy.usesPrefix):
			c.fail(stepPath+".uses", "uses must start with "+policy.usesPrefix)
		}
	}

	runNode := mapping(step, "run")
	if policy.runLines == nil {
		if runNode != nil {
			c.fail(stepPath+".run", "unexpected run")
		}
	} else {
		run, ok := scalarValue(runNode)
		switch {
		case runNode == nil:
			c.fail(stepPath+".run", "missing run")
		case !ok:
			c.fail(stepPath+".run", "run must be a scalar")
		default:
			requireExactScriptLines(c, stepPath+".run", run, policy.runLines)
		}
	}

	expectOptionalExactScalars(c, stepPath+".with", mapping(step, "with"), policy.with)
	expectOptionalExactScalars(c, stepPath+".env", mapping(step, "env"), policy.env)
}

func (c *checker) checkActionPins(jobs *yaml.Node) {
	for _, ref := range actionUses(jobs) {
		action, version, ok := strings.Cut(ref.uses, "@")
		if !ok || action == "" || !shaRef.MatchString(version) {
			c.fail(ref.path+".uses", "action must be pinned by 40-character SHA")
		}
	}
}

func (c *checker) checkCheckoutCredentials(jobs *yaml.Node) {
	for _, jobName := range mapKeys(jobs) {
		job := mapping(jobs, jobName)
		if _, ok := c.policy.job(jobName); ok {
			continue
		}
		for idx, step := range steps(job) {
			uses := scalar(mapping(step, "uses"))
			if !strings.HasPrefix(uses, "actions/checkout@") {
				continue
			}
			want := map[string]string{"persist-credentials": "false"}
			expectExactScalars(c, fmt.Sprintf("jobs.%s.steps[%d].with", jobName, idx), mapping(step, "with"), want)
		}
	}
}

func (c *checker) checkNoRunExpressions(jobs *yaml.Node) {
	for _, ref := range runSteps(jobs) {
		if strings.Contains(ref.run, "${{") {
			c.fail(ref.path+".run", "run steps must not interpolate GitHub expression contexts; pass values through env")
		}
	}
}

func checkAllowedSigners(repoRoot string, policy releasePolicy) []finding {
	const path = ".github/allowed_signers"
	in, err := os.ReadFile(filepath.Join(repoRoot, path)) // #nosec G304 -- Reads the fixed signer policy beneath the operator-selected local repository root.
	if err != nil {
		return []finding{{path: path, msg: err.Error()}}
	}
	if strings.ReplaceAll(string(in), "\r\n", "\n") != policy.expectedSigners {
		return []finding{{path: path, msg: "allowed_signers must exactly match the accepted maintainer signing keys"}}
	}
	return nil
}

func checkRequiredScripts(repoRoot string, policy releasePolicy) []finding {
	var findings []finding
	for _, path := range policy.requiredScripts {
		full := filepath.Join(repoRoot, path)
		info, err := os.Lstat(full)
		switch {
		case errors.Is(err, os.ErrNotExist):
			findings = append(findings, finding{path: path, msg: "missing required release helper"})
		case err != nil:
			findings = append(findings, finding{path: path, msg: err.Error()})
		case info.Mode()&os.ModeSymlink != 0:
			findings = append(findings, finding{path: path, msg: "required release helper must be a regular file"})
		case !info.Mode().IsRegular():
			findings = append(findings, finding{path: path, msg: "required release helper must be a regular file"})
		case info.Mode().Perm()&0o111 == 0:
			findings = append(findings, finding{path: path, msg: "required release helper must be executable"})
		}
	}
	return findings
}

func checkRequiredFiles(repoRoot string, policy releasePolicy) []finding {
	var findings []finding
	for _, path := range policy.requiredFiles {
		full := filepath.Join(repoRoot, path)
		info, err := os.Lstat(full)
		switch {
		case errors.Is(err, os.ErrNotExist):
			findings = append(findings, finding{path: path, msg: "missing required release support file"})
		case err != nil:
			findings = append(findings, finding{path: path, msg: err.Error()})
		case !info.Mode().IsRegular():
			findings = append(findings, finding{path: path, msg: "required release support file must be a regular file"})
		}
	}
	return findings
}

func checkRequiredConfigs(repoRoot string, policy releasePolicy) []finding {
	var findings []finding
	for _, config := range policy.requiredConfigs {
		full := filepath.Join(repoRoot, config.path)
		info, err := os.Lstat(full)
		switch {
		case errors.Is(err, os.ErrNotExist):
			findings = append(findings, finding{path: config.path, msg: "missing required release config"})
			continue
		case err != nil:
			findings = append(findings, finding{path: config.path, msg: err.Error()})
			continue
		case info.Mode()&os.ModeSymlink != 0:
			findings = append(findings, finding{path: config.path, msg: "required release config must not be a symlink"})
			continue
		case info.IsDir():
			findings = append(findings, finding{path: config.path, msg: "expected file, got directory"})
			continue
		case !info.Mode().IsRegular():
			findings = append(findings, finding{path: config.path, msg: "required release config must be a regular file"})
			continue
		}

		root, err := loadYAML(full)
		if err != nil {
			findings = append(findings, finding{path: config.path, msg: err.Error()})
			continue
		}
		findings = append(findings, checkSyftReleaseConfig(config.path, root, config)...)
	}
	return findings
}

func checkSyftReleaseConfig(path string, root *yaml.Node, policy releaseConfigPolicy) []finding {
	c := checker{path: path}
	c.checkDuplicateKeys("$", root)
	if len(c.findings) > 0 {
		return c.findings
	}
	if root.Kind != yaml.MappingNode {
		c.fail("$", "release config must be a mapping")
		return c.findings
	}
	expectOnlyKeys(&c, "$", root, []string{"source", "exclude"})
	expectExactScalars(&c, "source", mapping(root, "source"), map[string]string{"name": policy.sourceName})
	expectExactStringSequence(&c, "exclude", mapping(root, "exclude"), policy.excludes)
	return c.findings
}

func expectExactStringSequence(c *checker, nodePath string, n *yaml.Node, want []string) {
	if n == nil {
		c.fail(nodePath, "missing sequence")
		return
	}
	if n.Kind != yaml.SequenceNode {
		c.fail(nodePath, "must be a sequence")
		return
	}
	got := make([]string, 0, len(n.Content))
	for idx, item := range n.Content {
		value, ok := scalarValue(item)
		if !ok {
			c.fail(fmt.Sprintf("%s[%d]", nodePath, idx), "must be a scalar")
			continue
		}
		got = append(got, value)
	}
	if !slices.Equal(got, want) {
		c.fail(nodePath, fmt.Sprintf("sequence must exactly match accepted release policy: got %q, want %q", got, want))
	}
}

func expectScalars(c *checker, nodePath string, n *yaml.Node, want map[string]string) bool {
	if n == nil {
		c.fail(nodePath, "missing mapping")
		return false
	}
	if n.Kind != yaml.MappingNode {
		c.fail(nodePath, "must be a mapping")
		return false
	}
	for key, expected := range want {
		child := mapping(n, key)
		if child == nil && expected == "" {
			// A missing key would otherwise read as "" and satisfy an
			// accepted empty value, such as the setup-go GOTOOLCHAIN override.
			c.fail(nodePath+"."+key, "missing key; want explicit empty value")
			continue
		}
		expectExactScalar(c, nodePath+"."+key, child, expected)
	}
	return true
}

func expectExactScalars(c *checker, nodePath string, n *yaml.Node, want map[string]string) {
	if !expectScalars(c, nodePath, n, want) {
		return
	}
	for _, key := range mapKeys(n) {
		if _, ok := want[key]; !ok {
			c.fail(nodePath+"."+key, "unexpected key")
		}
	}
}

func expectExactScalar(c *checker, nodePath string, n *yaml.Node, want string) {
	got, ok := scalarValue(n)
	if n != nil && !ok {
		c.fail(nodePath, "must be a scalar")
		return
	}
	if got != want {
		c.fail(nodePath, fmt.Sprintf("got %q, want %q", got, want))
	}
}

func expectOptionalExactScalar(c *checker, nodePath string, n *yaml.Node, want string) {
	if want == "" {
		if n != nil {
			c.fail(nodePath, "unexpected value")
		}
		return
	}
	got, ok := scalarValue(n)
	if n != nil && !ok {
		c.fail(nodePath, "must be a scalar")
		return
	}
	if got != want {
		c.fail(nodePath, fmt.Sprintf("got %q, want %q", got, want))
	}
}

func expectOptionalExactScalars(c *checker, nodePath string, n *yaml.Node, want map[string]string) {
	if want == nil {
		if n != nil {
			c.fail(nodePath, "unexpected mapping")
		}
		return
	}
	expectExactScalars(c, nodePath, n, want)
}

func expectOnlyKeys(c *checker, nodePath string, n *yaml.Node, want []string) {
	if n == nil || n.Kind != yaml.MappingNode {
		c.fail(nodePath, "missing mapping")
		return
	}
	for _, key := range mapKeys(n) {
		if !contains(want, key) {
			c.fail(nodePath+"."+key, "unexpected key")
		}
	}
}

func requireExactScriptLines(c *checker, nodePath, run string, want []string) {
	lines := scriptLines(run)
	if slices.Equal(lines, want) {
		return
	}
	c.fail(nodePath, fmt.Sprintf("script lines must exactly match accepted release policy: got %q, want %q", lines, want))
}

func scriptLines(run string) []string {
	var out []string
	for line := range strings.SplitSeq(run, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out
}

type actionRef struct {
	path string
	uses string
}

func actionUses(jobs *yaml.Node) []actionRef {
	var out []actionRef
	for _, jobName := range mapKeys(jobs) {
		job := mapping(jobs, jobName)
		for idx, step := range steps(job) {
			if uses := scalar(mapping(step, "uses")); uses != "" {
				out = append(out, actionRef{path: fmt.Sprintf("jobs.%s.steps[%d]", jobName, idx), uses: uses})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].path < out[j].path })
	return out
}

type runRef struct {
	path string
	run  string
}

func runSteps(jobs *yaml.Node) []runRef {
	var out []runRef
	for _, jobName := range mapKeys(jobs) {
		job := mapping(jobs, jobName)
		for idx, step := range steps(job) {
			if run := scalar(mapping(step, "run")); run != "" {
				out = append(out, runRef{path: fmt.Sprintf("jobs.%s.steps[%d]", jobName, idx), run: run})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].path < out[j].path })
	return out
}

func stepIdentity(step *yaml.Node) string {
	return stepIdentityFromFields(scalar(mapping(step, "name")), scalar(mapping(step, "uses")))
}

func stepIdentityFromFields(name, uses string) string {
	if name != "" {
		return name
	}
	if uses != "" {
		action, _, _ := strings.Cut(uses, "@")
		return "uses:" + action
	}
	return "unnamed"
}

func steps(job *yaml.Node) []*yaml.Node {
	n := mapping(job, "steps")
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	return n.Content
}

func needs(job *yaml.Node) []string {
	n := mapping(job, "needs")
	switch {
	case n == nil:
		return nil
	case n.Kind == yaml.ScalarNode:
		return []string{n.Value}
	case n.Kind == yaml.SequenceNode:
		return seqStrings(n)
	default:
		return nil
	}
}

func mapping(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

func scalar(n *yaml.Node) string {
	value, _ := scalarValue(n)
	return value
}

func scalarValue(n *yaml.Node) (string, bool) {
	if n == nil || n.Kind != yaml.ScalarNode {
		return "", false
	}
	return n.Value, true
}

func seqStrings(n *yaml.Node) []string {
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	out := make([]string, 0, len(n.Content))
	for _, item := range n.Content {
		out = append(out, scalar(item))
	}
	return out
}

func mapKeys(n *yaml.Node) []string {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	out := make([]string, 0, len(n.Content)/2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		out = append(out, n.Content[i].Value)
	}
	sort.Strings(out)
	return out
}

func yamlPath(parent, child string) string {
	if parent == "" || parent == "$" {
		return child
	}
	return parent + "." + child
}

func contains(items []string, want string) bool {
	return slices.Contains(items, want)
}

func sameStringSet(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for _, item := range got {
		if !contains(want, item) {
			return false
		}
	}
	for _, item := range want {
		if !contains(got, item) {
			return false
		}
	}
	return true
}

func sortFindings(findings []finding) {
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].path == findings[j].path {
			return findings[i].msg < findings[j].msg
		}
		return findings[i].path < findings[j].path
	})
}
