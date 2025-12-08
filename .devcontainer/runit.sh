#!/bin/bash
docker run -d --name nanocms-dev \
  -v /home/calaixer/devel/nanoCMS:/workspace \
  -w /workspace \
  -p 8081:8080 \
  nanocms-dev \
  sleep infinity