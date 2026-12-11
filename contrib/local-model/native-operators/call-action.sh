#!/bin/zsh
set -eu
: "${MLX_CLIENT_OUTPUT:?Set MLX_CLIENT_OUTPUT to the installed source-state caller directory}"
exec "$MLX_CLIENT_OUTPUT/human-action"
