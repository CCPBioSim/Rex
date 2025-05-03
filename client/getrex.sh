#!/bin/bash

# Get CPU architecture from uname command
cpu_arch=$(uname -m)

# Check if Mac (Darwin) or Windows (CYGWIN_NT)
if [[ $OSTYPE == "darwin"* ]]; then
  os_name="darwin"
  extension=""
elif [[ $OSTYPE == "msys" || $OSTYPE == "cygwin" || $OSTYPE == "cygwin_nt" 
]]; then
  os_name="windows"
  extension=".exe"
else
  # Assume it's Linux (or another Unix-like OS)
  os_name="linux"
  extension=""
fi

# Get hardware platform (e.g. x86_64, armv7l) from getconf command
platform=$(getconf LONG_BIT)

# Identify specific processor types based on CPU architecture and hardware platform
case $cpu_arch in
  i386 | i686)
    cpu_type="x86"
    ;;
  amd64 | x86_64)
    cpu_type="amd64"
    ;;
  armv7l | aarch64)
    cpu_type="arm64"
    ;;
  *)
    cpu_type=$cpu_arch
    ;;
esac

echo -n "Downloading rex..."
curl -s -L -o rex https://bitbucket.org/claughton/rex/downloads/rex-${os_name}-${cpu_type}${extension}
echo " done."
echo "Now make rex executable and install in a suitable directory"
