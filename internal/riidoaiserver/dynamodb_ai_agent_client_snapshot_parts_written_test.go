package riidoaiserver

import "slices"

// snapshotPartsWrittenWithoutLinks are the parts a snapshot without pending
// comment links writes: the links part is written only while links exist.
var snapshotPartsWrittenWithoutLinks = slices.DeleteFunc(slices.Clone(dynamoDBAIAgentClientSnapshotPartNames), func(name string) bool {
	return name == dynamoDBAIAgentClientSnapshotPartCommentThreadLinks
})
