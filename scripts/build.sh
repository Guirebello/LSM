#!/bin/bash

echo "Iniciando processo de build..."
echo "Verificando dependências..."

# Simular verificação de dependências
sleep 1
echo "✓ Dependências verificadas"

echo "Compilando projeto..."
# Simular compilação
for i in {1..10}; do
    echo "Compilando arquivo $i/10..."
    sleep 0.5
done

echo "✓ Compilação concluída"
echo "Build finalizado com sucesso!"

