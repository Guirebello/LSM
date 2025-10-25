#!/bin/bash

echo "Olá! Este é um script de exemplo."
echo "Data atual: $(date)"
echo "Usuário: $(whoami)"
echo "Diretório atual: $(pwd)"

for i in {1..5}; do
    echo "Contagem: $i"
    sleep 1
done

echo "Script finalizado!"

