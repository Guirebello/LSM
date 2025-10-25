#!/bin/bash

echo "=== Teste de Output ==="
echo "Este script testa se o output aparece na interface"
echo ""

echo "Contando de 1 a 5:"
for i in {1..5}; do
    echo "Número: $i"
    sleep 0.5
done

echo ""
echo "Teste de cores:"
echo -e "\033[32mVerde\033[0m"
echo -e "\033[31mVermelho\033[0m"
echo -e "\033[34mAzul\033[0m"

echo ""
echo "Teste de caracteres especiais:"
echo "Acentos: áéíóú"
echo "Símbolos: @#$%&*()"
echo "Unicode: 🚀 ✨ 💻"

echo ""
echo "=== Fim do Teste ==="
