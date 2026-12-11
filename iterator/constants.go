package iterator

// maxPreallocate is the largest capacity that Map and Slice reserve up front for an Iterator's
// reported count, because make() panics on a capacity too large to allocate.
const maxPreallocate = 1024
