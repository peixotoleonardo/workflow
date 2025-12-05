#!/bin/bash

# Quick start script para Workflow Engine

echo "🚀 Workflow Engine - Quick Start"
echo "=================================="
echo ""

# Verificar Go
if ! command -v go &> /dev/null; then
    echo "❌ Go não está instalado. Por favor, instale Go 1.25.4 ou superior"
    exit 1
fi

echo "✅ Go encontrado: $(go version)"
echo ""

# Download de dependências
echo "📦 Baixando dependências..."
cd "$(dirname "$0")" || exit
go mod download
echo "✅ Dependências baixadas"
echo ""

# Build
echo "🔨 Compilando projeto..."
go build -o bin/workflow-server ./cmd/worker/
if [ $? -eq 0 ]; then
    echo "✅ Build bem-sucedido!"
    echo ""
    echo "🎯 Para iniciar o servidor:"
    echo "   ./bin/workflow-server"
    echo ""
    echo "📚 O servidor rodará em http://localhost:8080"
    echo ""
    echo "💡 API endpoints:"
    echo "   - GET  /health                          (health check)"
    echo "   - GET  /api/workflows                   (listar workflows)"
    echo "   - POST /api/workflows                   (criar workflow)"
    echo "   - GET  /api/workflows/{id}              (obter workflow)"
    echo "   - PUT  /api/workflows/{id}              (atualizar workflow)"
    echo "   - POST /api/workflows/{id}/execute      (executar workflow)"
    echo "   - DELETE /api/workflows/{id}            (deletar workflow)"
    echo "   - GET  /api/components                  (listar componentes)"
    echo ""
    echo "📝 Para testar a API:"
    echo "   bash scripts/demo.sh"
else
    echo "❌ Build falhou. Verifique os erros acima."
    exit 1
fi
