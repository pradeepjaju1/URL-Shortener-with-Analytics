# Scalable URL Shortener with Analytics

This project demonstrates how to build a **production-ready scalable system** using **Golang, Docker, and Kubernetes**.  
It is designed as a portfolio project to showcase **distributed systems, cloud-native design, and DevOps practices**.

---

## 📐 High-Level Architecture

![Architecture Diagram](docs/url_shortener_hld.png)

---

## 🔹 Architecture Components

1. **Users**  
   - ~1M total, 100k daily active users.  
   - ~5M requests/day (~60 RPS peak).  

2. **Ingress / API Gateway**  
   - Entry point for all traffic.  
   - Load balances requests across Go API Pods.  

3. **Go API Pods (Stateless)**  
   - 3 replicas (scalable via HPA).  
   - Handle URL shortening + redirects.  
   - Stateless → easy to scale horizontally.  

4. **Redis (Cache)**  
   - Stores hot URL mappings for faster lookups.  
   - ~80–90% cache hit ratio.  

5. **PostgreSQL (Database)**  
   - Stores persistent URL mappings + analytics logs.  
   - 1 Primary (4 vCPU / 8GB) + 1 Replica (2 vCPU / 4GB).  
   - Handles cache misses (~20%).  

6. **Analytics Worker**  
   - Processes logs asynchronously.  
   - Handles ~60 events/sec for analytics aggregation.  

7. **Monitoring (Prometheus + Grafana)**  
   - Collects metrics (latency, throughput, pod scaling).  
   - Visualizes dashboards.  

---

## 📊 Scaling Assumptions

- **Users**: 1M total, 100k DAU.  
- **Requests**: ~5M/day, ~60 RPS peak.  
- **Read-heavy system**: ~99% redirects (GET), ~1% URL creations (POST).  
- **Pods**: Each Go pod handles ~1000 RPS. Running 3 replicas ensures HA + scaling.  
- **Redis**: 2 vCPU, 4GB (handles hot lookups).  
- **Postgres**: Primary + Replica. Writes low (~0.6/s), Reads offloaded to cache/replica.  

---

## 🛠️ Tech Stack

- **Backend**: Golang (REST API)  
- **Database**: PostgreSQL  
- **Cache**: Redis  
- **Containerization**: Docker  
- **Orchestration**: Kubernetes (Deployments, Services, Ingress, HPA)  
- **Monitoring**: Prometheus + Grafana  
- **CI/CD**: GitHub Actions (optional)  

---

## 🎯 Why this Project?

- Demonstrates **system design** skills.  
- Hands-on with **Go, Docker, Kubernetes**.  
- Resume-ready project for product-based companies.  
