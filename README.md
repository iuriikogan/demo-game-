# pacaneleGPT Enterprise Golang Backend

**pacaneleGPT** is a production-grade backend API built in Golang and powered by **Google Cloud Vertex AI (Gemini 3.1)**. It provides real-time odds calculation, sports bet analysis, and Blackjack/Baccarat optimal strategy advice for cross-platform Android and iOS mobile applications in gambling venues and sportsbooks.

---

## Architecture & GCP Infrastructure

- **Compute**: GCP Cloud Run (v2) serverless container service.
- **AI Engine**: Official GCP Vertex AI SDK (`cloud.google.com/go/vertexai`) with **Gemini 3.1 Flash** and **Gemini 3.1 Pro**.
- **Security & Secrets**: GCP Secret Manager & IAM Least Privilege Service Accounts.
- **IaC**: Terraform with mandatory enterprise FinOps tagging (`environment`, `owner`, `cost-center`, `managed-by: terraform`).
- **CI/CD**: Cloud Build pipeline (`cloudbuild.yaml`) featuring automated SAST (`trivy`), linting (`go vet`), container image scanning, and automated deployment.

---

## Quickstart & Local Execution

### Prerequisites:
- Go 1.23+
- Docker
- GCP Application Default Credentials (`gcloud auth application-default login`)

### 1. Run Backend Server Locally
```bash
export GCP_PROJECT_ID="pacanelegpt-prod-01"
export GCP_LOCATION="europe-west3"
export PORT="8080"

go run cmd/server/main.go
```

### 2. Verify Health Check
```bash
curl http://localhost:8080/healthz
```

---

## API Endpoints & Usage Examples

### 1. Analyze Sports Bet Odds (`POST /api/v1/odds/sports`)
```bash
curl -X POST http://localhost:8080/api/v1/odds/sports \
  -H "Content-Type: application/json" \
  -d '{
    "sport": "Football",
    "match_name": "FCSB vs CFR Cluj",
    "bet_type": "1X2",
    "decimal_odds": 2.10,
    "estimated_prob": 0.55,
    "stake_amount": 100.0
  }'
```

### 2. Evaluate Card Game Strategy (`POST /api/v1/strategy/card-game`)
```bash
curl -X POST http://localhost:8080/api/v1/strategy/card-game \
  -H "Content-Type: application/json" \
  -d '{
    "game_type": "blackjack",
    "player_hand": ["10", "6"],
    "dealer_up_card": "7",
    "true_count": 1.5
  }'
```

### 3. Ask pacaneleGPT Assistant (`POST /api/v1/assistant/chat`)
```bash
curl -X POST http://localhost:8080/api/v1/assistant/chat \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "Care este cea mai buna strategie la Baccarat cand vrei sa pariezi pe Banker vs Tie?",
    "use_pro_model": false
  }'
```

---

## Infrastructure Deployment (Terraform)

```bash
cd terraform
terraform init
terraform plan
terraform apply -var="project_id=pacanelegpt-prod-01" -var="environment=prod"
```
