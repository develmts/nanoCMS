#!/bin/bash
docker run -d --name nanocms-dev \
  -v /home/calaixer/devel/nanoCMS:/workspace \
  -v /home/calaixer/.ssh:/root/.ssh:ro \
  -w /workspace \
  -p 8081:8080 \
  nanocms-dev \
  sleep infinity