#!/bin/bash
# Makes a small virtax machine with Debian 13 and gdb, and prints its id: export MACHINE=$(./machine.sh [DEBIAN PACKAGE...])
# CPUS and MEMORY change its size, DEBIAN names another registry's copy of the image. It needs vx and jq.
set -e -o pipefail
trap '[ $? = 0 ] || { # what was made goes again
  set +e
  if [ "$machine" ]; then vx machine stop $machine --force --wait; vx machine remove $machine --disks boot; elif [ "$disk" ]; then vx disk remove $disk; fi
  [ -z "$net" ] || vx network remove $net; } >&2' EXIT
net=$(vx network create --name whodunit --json | jq -r .id)
disk=$(vx disk from-image ${DEBIAN:-docker.io/library/debian:13} --name whodunit --json | jq -r .id); vx disk wait $disk >&2
machine=$(vx machine create $disk --name whodunit --cpus ${CPUS:-2} --memory ${MEMORY:-1G} --net eth0=$net --wait --json -- sleep infinity | jq -r .id)
vx machine exec $machine -- sh -c 'apt-get update -q && apt-get install -y -q gdb "$@"' sh "$@" >&2
echo $machine
