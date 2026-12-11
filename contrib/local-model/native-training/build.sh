#!/bin/zsh
set -eu
: "${MLX_NATIVE_BUILD:?Set MLX_NATIVE_BUILD to the existing MLX build}"
products="$MLX_NATIVE_BUILD/Build/Products/Release"
includes="$MLX_NATIVE_BUILD/SourcePackages/checkouts"
source_dir=${0:A:h}
out="$PWD/bin/native-training-audits"
mkdir -p "$out"
flags=()
for module in "$MLX_NATIVE_BUILD/Build/Intermediates.noindex/GeneratedModuleMaps"/*.modulemap; do
 flags+=(-Xcc "-fmodule-map-file=$module")
done
for folder in "$includes"/{mlx-swift/Source/Cmlx/include,swift-atomics/Sources/_AtomicsShims/include,swift-numerics/Sources/_NumericsShims/include,yyjson/src,swift-nio/Sources/*/include}; do
 flags+=(-Xcc "-I$folder")
done
objects=("$products"/*.o)
common=(-parse-as-library -target arm64-apple-macos14.0 -O -j 2
 -I "$products" -F "$products/PackageFrameworks" "${flags[@]}")
frameworks=(-framework Foundation -framework Metal -framework Accelerate
 -framework CoreML -lc++)
ruby "$source_dir/mutations.rb"
for kind in loss constraint; do
 helper=LossObjective
 audit=LossAudit
 [[ "$kind" != constraint ]] || helper=UpdateConstraint
 [[ "$kind" != constraint ]] || audit=ConstraintAudit
 variants=(good)
 if [[ "$kind" == loss ]]; then variants+=(normalizer mask)
 else variants+=(pass all)
 fi
 for variant in "${variants[@]}"; do
  implementation="$source_dir/$helper.swift"
  [[ "$variant" == good ]] || implementation="$out/$kind-$variant.swift"
  xcrun swiftc "${common[@]}" "$implementation" "$source_dir/$audit.swift" \
   "${objects[@]}" "${frameworks[@]}" -o "$out/$kind-$variant"
 done
done
cp -R "$products"/{mlx-swift_Cmlx,swift-crypto_Crypto,swift-transformers_Hub}.bundle "$out/"
