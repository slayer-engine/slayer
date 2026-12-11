#!/bin/zsh
set -eu
: "${MLX_NATIVE_BUILD:?Set MLX_NATIVE_BUILD to the existing native MLX build directory}"
products="$MLX_NATIVE_BUILD/Build/Products/Release"
lens_module_maps="$MLX_NATIVE_BUILD/Build/Intermediates.noindex/GeneratedModuleMaps"
includes="$MLX_NATIVE_BUILD/SourcePackages/checkouts"
flags=()
for module in "$lens_module_maps"/*.modulemap;do flags+=(-Xcc "-fmodule-map-file=$module");done
for folder in "$includes"/{mlx-swift/Source/Cmlx/include,swift-atomics/Sources/_AtomicsShims/include,swift-numerics/Sources/_NumericsShims/include,yyjson/src,swift-nio/Sources/*/include};do
 flags+=(-Xcc "-I$folder")
done
objects=("$products"/*.o)
mkdir -p bin
for entry in Backend AblationBackend;do
 binary=native-lens-backend
 [[ "$entry" != AblationBackend ]] || binary=native-ablation-backend
 xcrun swiftc -parse-as-library -target arm64-apple-macos14.0 -O -j 2 -module-name SlayerNativeLens -I "$products" -F "$products/PackageFrameworks" "${flags[@]}" contrib/local-model/native-lens/{ProbeModel,GatedDelta,Common}.swift "contrib/local-model/native-lens/$entry.swift" "${objects[@]}" -framework Foundation -framework Metal -framework Accelerate -framework CoreML -lc++ -o "bin/$binary"
done
cp -R "$products"/{mlx-swift_Cmlx,swift-crypto_Crypto,swift-transformers_Hub}.bundle bin/
