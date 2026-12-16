#!/bin/sh
set -eu

# The supervisor starts one child at a time. After an unclean exit, reclaim
# only a TUN marked as ours. A name collision with another interface is left alone.
if /sbin/ifconfig -g pangolinsite 2>/dev/null | grep -qx pangolin0; then
    /sbin/ifconfig pangolin0 destroy
fi
exec /usr/local/libexec/pangolin up site --config-file /var/run/pangolin/site.json
