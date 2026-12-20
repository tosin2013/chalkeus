package author

// 057 reference-build codes (specs/057-auto-reference/data-model.md).
const (
	CodeReferenceExists        = "REFERENCE_EXISTS"
	CodeReferenceNoneRecorded  = "REFERENCE_NONE_RECORDED"
	CodeReferenceNoHiddenTests = "REFERENCE_NO_HIDDEN_TESTS"
	CodeReferenceModelSame     = "REFERENCE_MODEL_SAME"
	CodeReferenceBaseFails     = "REFERENCE_BASE_FAILS"
	CodeReferenceIsolation     = "REFERENCE_ISOLATION"
	CodeReferenceCapped        = "REFERENCE_CAPPED"
	CodeReferenceNotBuilt      = "REFERENCE_NOT_BUILT"
	CodeReferenceBuilt         = "REFERENCE_BUILT"
	CodeReferenceHost          = "REFERENCE_HOST_UNSUPPORTED"
)

// refDetail is what each code tells the owner.
var refDetail = map[string]string{
	CodeReferenceExists:        "the companion already has a current reference for this item; pass --replace to build a new one",
	CodeReferenceNoneRecorded:  "the owner recorded reference: none for this item; forge builds no reference for it",
	CodeReferenceNoHiddenTests: "the item has no merged hidden tests; a reference only proves hidden tests",
	CodeReferenceModelSame:     "no reference model other than the workers' first model; set FORGE_REFERENCE_MODEL or list a second model in FORGE_MODELS",
	CodeReferenceBaseFails:     "the project's own tests fail on the base, so no reference can be judged; fix the base first",
	CodeReferenceIsolation:     "an isolation check failed; the build was discarded before grading or publishing",
	CodeReferenceCapped:        "the build hit its spend cap, token cap or deadline; no pull request was opened",
	CodeReferenceNotBuilt:      "no reference passing the project's own checks could be built; the spec, plan or tasks may not be buildable yet",
	CodeReferenceHost:          "the companion pull request is opened through GitHub; this target's Git host isn't supported yet, so nothing was built",
	CodeReferenceBuilt:         "a reference passing the project's own checks was built and opened on the companion for review",
}

// RefDetail is the one-line explanation of a 057 code ("" for an unknown code).
func RefDetail(code string) string { return refDetail[code] }
