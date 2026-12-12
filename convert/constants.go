package convert

// maxDepth is the deepest level of nesting that a converter follows before it returns its default.
// It also stops a value that contains itself, which would otherwise overflow the stack.
const maxDepth = 10_000

// maxPreallocate is the largest capacity reserved up front for a list whose length an ArrayGetter
// reports, because make() panics on a capacity too large to allocate.
const maxPreallocate = 1024

// maxReaderBytes is the most that StringOk reads from an io.Reader, which bounds its allocation
const maxReaderBytes = 10 << 20
