#!/bin/bash
echo "Attemping to kill OneAuth services..."

# Windows specific kill commands
taskkill //F //IM one-auth.exe 2>/dev/null
taskkill //F //IM kratos.exe 2>/dev/null
taskkill //F //IM hydra.exe 2>/dev/null
taskkill //F //IM one-auth 2>/dev/null
taskkill //F //IM kratos 2>/dev/null
taskkill //F //IM hydra 2>/dev/null

echo "Processes killed."
