#!/bin/zsh
set -eu
: "${MLX_TOOLCHAIN_ROOT:?Set MLX_TOOLCHAIN_ROOT to a shared source and build directory}"
source_dir=${0:A:h}
ruby "$source_dir/prepare.rb"
(cd "$MLX_TOOLCHAIN_ROOT/examples" && xcodebuild -scheme llm-tool -configuration Release -derivedDataPath "$MLX_TOOLCHAIN_ROOT/build" -clonedSourcePackagesDirPath "$MLX_TOOLCHAIN_ROOT/packages" -disableAutomaticPackageResolution -skipPackageUpdates -skipMacroValidation -jobs 2 build)
ruby "$source_dir/check.rb"
ruby "$source_dir/record-build.rb"
