set shell := ["bash", "-euo", "pipefail", "-c"]

app := "app/opsbeacon"
export ANSIBLE_CONFIG := "ansible/ansible.cfg"
version := `git describe --tags --always --dirty 2>/dev/null || echo dev`

default:
    @just --list

[private]
guard env:
    @[[ "{{env}}" == staging || "{{env}}" == production ]] || { echo "env must be staging or production" >&2; exit 1; }
    @if [[ "{{env}}" == production ]]; then read -rp "You are changing PRODUCTION. Type 'production' to continue: " a; [[ "$a" == production ]] || { echo "aborted" >&2; exit 1; }; fi

test:
    cd {{app}} && go vet ./... && go test ./...

build:
    cd {{app}} && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.version={{version}}" -o dist/opsbeacon ./cmd/server

image tag=version:
    docker build --build-arg VERSION={{tag}} -t opsbeacon:{{tag}} {{app}}

up:
    docker compose up -d --build

down:
    docker compose down

health:
    curl -fsS http://localhost:4566/_floci/health | jq -c '{env: "staging", status, version}'
    curl -fsS http://localhost:4567/_floci/health | jq -c '{env: "production", status, version}'

tf-bootstrap env: (guard env)
    terraform -chdir=infra/live/{{env}}/bootstrap init -input=false
    terraform -chdir=infra/live/{{env}}/bootstrap apply

tf-plan env:
    terraform -chdir=infra/live/{{env}}/app init -input=false
    terraform -chdir=infra/live/{{env}}/app plan -out=tfplan

tf-apply env: (guard env)
    terraform -chdir=infra/live/{{env}}/app apply tfplan

configure env *args: (guard env)
    ansible-playbook -i ansible/inventories/{{env}}/hosts.yml ansible/playbooks/site.yml --diff {{args}}

kind-up env:
    kind create cluster --config local/kind/{{env}}.yaml

kind-down env: (guard env)
    kind delete cluster --name {{env}}

k8s-deploy env tag: (guard env)
    docker image inspect opsbeacon:{{tag}} >/dev/null 2>&1 || docker build --build-arg VERSION={{tag}} -t opsbeacon:{{tag}} {{app}}
    kind load docker-image opsbeacon:{{tag}} --name {{env}}
    kubectl --context kind-{{env}} apply -k deploy/k8s/overlays/{{env}}
    kubectl --context kind-{{env}} -n opsbeacon rollout status deploy/opsbeacon --timeout=120s

promote tag:
    cd deploy/k8s/overlays/production && kustomize edit set image opsbeacon=opsbeacon:{{tag}}
    git diff -- deploy/k8s/overlays/production


ci: test
    test -z "$(gofmt -l {{app}})"
    terraform fmt -check -recursive infra
    for d in infra/live/*/*; do terraform -chdir=$d init -backend=false -input=false >/dev/null; terraform -chdir=$d validate -no-color; done
    terraform -chdir=infra/modules/opsbeacon-stack init -backend=false -input=false >/dev/null
    terraform -chdir=infra/modules/opsbeacon-stack test -no-color
    for e in staging production; do kubectl kustomize deploy/k8s/overlays/$e | kubeconform -strict -summary; done
    for e in staging production; do ansible-playbook -i ansible/inventories/$e/hosts.example.yml ansible/playbooks/site.yml --syntax-check; done
    d=$(mktemp -d); for e in staging production; do kubectl kustomize deploy/k8s/overlays/$e > $d/$e.yaml; done; trivy config --skip-version-check --exit-code 1 --severity HIGH,CRITICAL $d
    docker build -q -t opsbeacon:ci {{app}}
