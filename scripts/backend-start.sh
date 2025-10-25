#!/bin/bash

kitten @ set-tab-title "Run Core-Backend"

# Load environment variables from the local .env file
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"  # Get script's directory
ENV_FILE="$SCRIPT_DIR/config.env"

# Check if .env file exists and source it
if [[ -f "$ENV_FILE" ]]; then
    source "$ENV_FILE"
else
    echo "Error: config.env file not found in $SCRIPT_DIR"
    exit 1
fi

# Source nvm loading script
source $SCRIPT_DIR/nvm-load.sh

cd $LAYERS_DIR/layers-core-backend
nvm use
docker-compose up -d
yarn populate both
yarn start
