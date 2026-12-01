package tools

import "context"

// WriteJudge is asked, as a file tool's write lands, about the target as
// the kernel resolved it: real is the path of the file to be replaced,
// links resolved, spelled as the registry spells its roots. A non-nil
// error refuses the write before anything is created. The decision on a
// call is taken before the call runs, on the path as it was then; the
// judge is that same decision taken again where the write really goes
// (ADR-0127 §4).
type WriteJudge func(real string) error

type writeJudgeKey struct{}

// WithWriteJudge returns a context whose file-tool writes are judged
// again as they land.
func WithWriteJudge(ctx context.Context, j WriteJudge) context.Context {
	return context.WithValue(ctx, writeJudgeKey{}, j)
}

func writeJudge(ctx context.Context) WriteJudge {
	j, _ := ctx.Value(writeJudgeKey{}).(WriteJudge)
	return j
}
