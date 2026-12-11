# Native model provenance

The source model is adapted from ml-explore/mlx-swift-lm at 1c05248bb0899e2a7a4962b84d319cf12f4e12aa.

Qwen35.swift in the source build contains the previously applied gradient-path adjustment. These hashes identify the exact source files used.

```text
63830829534053bc3bc334cef37b0fe3c1dc65cd6f40ba084025c147cf77f88b  Libraries/MLXLLM/Models/Qwen35.swift
525cd3f830f1bb3bc8c97d0bf012c7e97b418194d23410ee64a2a68d0303e1e7  Libraries/MLXLLM/Models/Qwen35MoE.swift
47a95b4a599fa6d42c93d928a4dfd9751efea449a611e9e0091b730ea1b90388  Libraries/MLXLLM/Models/Qwen3Next.swift
d768511625785621056b51f789c82012403c85c5f064e7ae42d8b7fbcaed745d  Libraries/MLXLLM/Models/GatedDelta.swift

```

The native reader adds dense-model activation capture, retains the inference cache path, and uses the model final normalization and unembedding after Jacobian transport. It supports the 32-layer, 2560-wide dense model.
