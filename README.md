<h1 align="center">Prism</h1>

<p align="center"><strong>Canary &amp; Blue-Green Deployment Pipeline on AWS EKS</strong></p>


Prism is a progressive delivery platform built to reduce deployment risk and achieve zero-downtime releases on AWS EKS. It uses blue-green and canary deployments, weighted traffic routing, and metric-driven analysis to decide whether a new application version should be promoted or automatically rolled back.

## Architecture

```mermaid
flowchart TD
    T["Terraform · AWS EKS, VPC & IAM"] --> K["Kubernetes Cluster"]
    E["Docker → Amazon ECR"] --> R["Argo Rollouts"]
    K --> R
    U["Incoming Requests"] --> I["Istio · Weighted Routing"]
    I --> S["Stable Version"]
    I --> C["Canary Version"]
    R -->|Controls traffic weights| I
    S --> P["Prometheus"]
    C --> P
    P --> G["Grafana"]
    P --> A["Rollout Analysis · Health Gates"]
    A -->|Pass| R
    A -->|Fail · Abort and restore traffic| R
```

## Deployment Strategies

- **Rolling:** Kubernetes gradually replaces old pods with new ones, using readiness probes to determine when they can serve traffic.
- **Blue-Green:** Argo Rollouts maintains separate active and preview services. The new version is tested before moving production traffic to it.
- **Canary:** Istio gradually shifts traffic from the stable version to the new version using weighted routing, independently of pod replica counts.
- **Automated Rollback:** Argo Rollouts evaluates Prometheus metrics through AnalysisTemplates. A failing analysis aborts the rollout and restores traffic to the stable version.

## How It Works

1. Terraform provisions AWS infrastructure, and versioned Docker images are stored in Amazon ECR.
2. Argo Rollouts deploys the new application version alongside the stable version on EKS.
3. A preview service or weighted Istio route sends test traffic to the new version without immediately replacing the stable release.
4. Prometheus collects application and service-mesh metrics, while Grafana visualizes deployment behavior.
5. The rollout promotes a healthy version or aborts when health checks fail.

## Automated Health Gates

A new version must satisfy the configured Prometheus analysis conditions before promotion:

| Metric | Required threshold |
| --- | --- |
| Request volume | At least 100 requests in 2 minutes |
| Success rate (2xx/3xx) | ≥ 99% |
| Server error rate (5xx) | ≤ 1% |
| P95 response latency | ≤ 300 ms |

The blue-green analysis uses five measurements, a 30-second interval, a 120-second initial delay, and a failure limit of zero. These are rollout acceptance criteria, not measured availability or rollback benchmarks.

## Release Testing

Four versioned application images are used to exercise different release scenarios: a stable baseline, a healthy update, an error-prone update, and a high-latency update. The goal is to verify promotion for healthy releases and traffic restoration for unhealthy ones.

## Technology Stack

- **Infrastructure & Containers:** AWS EKS · ECR · VPC · IAM · Terraform · Docker · Kubernetes
- **Progressive Delivery:** Argo Rollouts · Blue-Green · Canary · Kubernetes Rolling Updates
- **Traffic Management:** Istio · Envoy · VirtualService
- **Observability:** Prometheus · PromQL · Grafana · kube-prometheus-stack
- **Deployment & Testing:** Helm · Git · Health Probes · Load Generation

## Challenges I Faced

- **Prometheus connectivity:** AnalysisRuns initially failed because `localhost:9090` was not reachable from the rollout controller. I changed the Prometheus address to its internal Kubernetes service DNS.
- **Missing metrics:** Even after resolving connectivity, some queries returned no data or zero requests. I had to investigate metric scraping, service labels, and whether the preview version was receiving traffic.
- **Canary traffic validation:** Pod replica ratios alone could not establish actual request distribution. Istio's weighted routing and service-mesh metrics provided the mechanism to evaluate traffic independently of replica counts.
- **Safe promotion:** An application responding to health probes is not necessarily healthy under load. I used request volume, success rate, error rate, and latency together to prevent premature promotion.
