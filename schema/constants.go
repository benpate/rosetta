package schema

// maxPathSegments is the most dot-separated segments that Set accepts in one path
const maxPathSegments = 64

// maxPathLength is the longest path, in bytes, that Set accepts and that an error repeats
const maxPathLength = 1024

// multipleOfTolerance is how far a float quotient may sit from a whole number and still count
// as a multiple, which forgives a value built by arithmetic such as 0.1 + 0.2
const multipleOfTolerance = 1e-9

// floatEpsilon is the gap between 1 and the next float64, which scales a float rounding error
const floatEpsilon = 2.220446049250313e-16
