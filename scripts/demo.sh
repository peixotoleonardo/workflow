#!/bin/bash

# Script para demonstrar a API do Workflow Engine

BASE_URL="http://localhost:8080"

echo "🚀 Workflow Engine API Demo"
echo "=============================="
echo ""

# 1. Health Check
echo "1️⃣  Health Check"
curl -s -X GET "$BASE_URL/health" | jq '.'
echo ""
echo ""

# 2. Listar componentes
echo "2️⃣  List Available Components"
curl -s -X GET "$BASE_URL/api/components" | jq '.'
echo ""
echo ""

# 3. Criar um novo workflow
echo "3️⃣  Create Workflow"
WORKFLOW_PAYLOAD='{
  "id": "demo-workflow-1",
  "name": "Demo Data Pipeline",
  "description": "A simple data processing workflow",
  "version": 1,
  "active": true,
  "nodes": [
    {
      "id": "input-1",
      "type": "input",
      "config": {
        "data": {
          "message": "Hello from Workflow Engine!",
          "timestamp": "2025-12-05T00:00:00Z"
        }
      },
      "position": { "x": 0, "y": 0 }
    },
    {
      "id": "passthrough-1",
      "type": "passthrough",
      "config": {},
      "position": { "x": 200, "y": 0 }
    },
    {
      "id": "output-1",
      "type": "output",
      "config": {},
      "position": { "x": 400, "y": 0 }
    }
  ],
  "edges": [
    {
      "id": "edge-1",
      "source": "input-1",
      "target": "passthrough-1"
    },
    {
      "id": "edge-2",
      "source": "passthrough-1",
      "target": "output-1"
    }
  ]
}'

curl -s -X POST "$BASE_URL/api/workflows" \
  -H "Content-Type: application/json" \
  -d "$WORKFLOW_PAYLOAD" | jq '.'
echo ""
echo ""

# 4. Listar workflows
echo "4️⃣  List Workflows"
curl -s -X GET "$BASE_URL/api/workflows" | jq '.'
echo ""
echo ""

# 5. Obter workflow específico
echo "5️⃣  Get Specific Workflow"
curl -s -X GET "$BASE_URL/api/workflows/demo-workflow-1" | jq '.'
echo ""
echo ""

# 6. Executar workflow
echo "6️⃣  Execute Workflow"
EXECUTION_RESULT=$(curl -s -X POST "$BASE_URL/api/workflows/demo-workflow-1/execute")
echo "$EXECUTION_RESULT" | jq '.'
echo ""

# Extrair execution ID
EXECUTION_ID=$(echo "$EXECUTION_RESULT" | jq -r '.executionId')
echo "Execution ID: $EXECUTION_ID"
echo ""
echo ""

# 7. Obter resultado de execução (se houver)
if [ ! -z "$EXECUTION_ID" ] && [ "$EXECUTION_ID" != "null" ]; then
  echo "7️⃣  Get Execution Details"
  curl -s -X GET "$BASE_URL/api/executions/$EXECUTION_ID" | jq '.'
  echo ""
  echo ""

  # 8. Listar todas as execuções do workflow
  echo "8️⃣  List All Executions for Workflow"
  curl -s -X GET "$BASE_URL/api/executions/workflow/demo-workflow-1" | jq '.'
  echo ""
fi

echo ""
echo "✅ Demo completed!"
