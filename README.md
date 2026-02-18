# Database Operator

A Kubernetes operator that deploys PostgreSQL, MongoDB, or Redis databases using a simple YAML configuration.

## Description

This operator simplifies database deployment in Kubernetes. Instead of manually creating StatefulSets, PersistentVolumeClaims, and configurations, just define a `Db` resource with your database type, credentials, and storage needs. The operator handles everything automatically.

**Supported Databases**: PostgreSQL, MongoDB, Redis

## Prerequisites

You need access to a Kubernetes or OpenShift cluster (local or remote):
- **Local options**: Minikube, kind, k3s, OpenShift Local (CRC), Docker Desktop with Kubernetes
- **Remote options**: Any managed Kubernetes service (GKE, EKS, AKS) or OpenShift cluster

You'll also need:
- `kubectl` CLI tool installed and configured
- Go 1.21+ (for development)
- Operator SDK (for development)

## How to Run

### Terminal 1: Start the Operator

```bash
make generate
make manifests
make install
make run
```

### Terminal 2: Deploy a Database

Create a YAML file (e.g., `temp.yaml`):

```yaml
apiVersion: cache.db.com/v1
kind: Db
metadata:
  name: db-sample
spec:
  dbtype: "redis"      # Options: postgresql, mongodb, redis
  user: "admin1"
  password: "1234"
  dbname: "dododo"
  storage: "1Gi"
  version: "latest"
```

Apply it:

```bash
kubectl apply -f temp.yaml
```

The operator will automatically create a StatefulSet with your database.

## More Examples

### PostgreSQL

```yaml
apiVersion: cache.db.com/v1
kind: Db
metadata:
  name: my-postgres
spec:
  dbtype: "postgresql"
  user: "postgres"
  password: "mypassword"
  dbname: "mydb"
  version: "16"
  storage: "5Gi"
```

### MongoDB

```yaml
apiVersion: cache.db.com/v1
kind: Db
metadata:
  name: my-mongo
spec:
  dbtype: "mongodb"
  user: "mongouser"
  password: "mongopass"
  dbname: "mydb"
  version: "7.0"
  storage: "5Gi"
```

## Check Your Database

```bash
kubectl get pods
kubectl get statefulsets
kubectl get db
kubectl get pvc
```

