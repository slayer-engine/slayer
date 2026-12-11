# vaults/human

rg search terms: posed human, face key, vault subject identity, Frame, Sample, PoseSource, ErrFaceUnavailable, human framing, primates HumanPose, face camera

**What it is.** Connects a vault subject's identity to the native posed-human framing: `Open` takes a scope, a version, a `Sample` and a `PoseSource` (a function giving a `HumanPose` and a subspace) and returns a `Frame`. The vault key is `face`; `ErrFaceUnavailable` is what it says when there is none.

**Where it sits.** Imported by `session` (`session/face_camera.go`). It leans on `vaults`, `maths`, `manufactory/bioforms/framing` and `manufactory/manufacture/animals/vertebrates/mammals/primates`. Not to be confused with `manufactory/bioforms/framing`, which it calls.

**Start reading at.** `face.go`, which is the whole package.
