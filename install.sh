#!/bin/bash

echo "passgo"
echo "by ShadowNetter"
echo
echo "cloning into repo..."
git clone https://github.com/ShadowNetter-Official/passgo
cd passgo/
echo "done"
echo
echo "building package..."
go build
echo "done"
echo
echo "installing passgo..."
sudo cp passgo /bin/
echo "done"
echo
echo "to remove passgo:"
echo "sudo rm /bin/passgo"
