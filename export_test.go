package backlog

// OptionName returns the name set on opt by the option method that built it,
// or "" if opt was not built by this package. It lets the external tests
// check that every option method names its option.
func OptionName(opt RequestOption) string {
	if ro, ok := opt.(*requestOption); ok {
		return ro.opt.Name()
	}
	return ""
}
