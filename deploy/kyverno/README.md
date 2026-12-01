# Admission with Kyverno

How a new Pod gets the CPU, memory and node pool that a platform module recommends.

| File | What it does |
|---|---|
| `kube-res-foresight-requests.yaml` | Sets the requests (and managed limits) of **one container**, and the node pool selector, of new Pods. |
| `kube-res-foresight-require-module.yaml` | Optional and strict: **refuses** a Deployment, StatefulSet or DaemonSet that no module manages, in the namespaces you list. |

Replicas are never changed by admission; they belong to the operator.

**Status.** The platform side (the API, its answers and records) is covered by Go tests, and the requests and answers below were taken
from a running platform with demo data. A test also checks that the policy sends the parameters the API reads and takes only fields the
answer has. **The policy as it is now has not been run in a Kubernetes cluster**: check it with the commands under "Verify in a cluster"
before relying on it.

## When a Pod is changed

All of these have to hold; otherwise the Pod is created exactly as declared, without an error.

1. The platform setting `forecast.allow_admission_mode` is `true` (a change takes up to 10 seconds to be read).
2. A module of **this cluster** has the Pod's namespace, workload kind and workload name.
3. The module is enabled, in run mode `admission` or `auto`, and not in bypass.
4. One of the decision modes is on, its newest recommendation has not expired and is not marked "shown only".
5. The container to change is known: the one the module names (field `container`), else the only container of the Pod.
6. The recommended figure is inside the module's bounds and, where the module manages no limit, not above the container's limit.

A workload without a module is never changed.

## Install

```bash
# a developer credential that holds only "Admission Recommendations (read)" (System > Developer credentials)
kubectl -n kyverno create secret generic kube-res-foresight-admission --from-literal=credential='<access key>:<access secret>'
# lets the Kyverno admission controller read that Secret and no other
kubectl apply -f deploy/testbed/kyverno-credential.yaml
sed 's#PLATFORM_URL#http://kube-res-foresight.monitoring.svc:8080#' deploy/kyverno/kube-res-foresight-requests.yaml | kubectl apply -f -
```

Replace the URL with the platform's address as the Kyverno Pods reach it. For a cluster other than the platform's default one, bind the
credential to that cluster on the platform's clusters page; an unbound credential acts for the default cluster only.

## The question

One request per Pod. `containers` lists every container of the Pod as `name~cpu request~memory request~cpu limit~memory limit`,
comma separated, with nothing where a value is not declared.

```
GET /api/v1/admission/recommendations?namespace=shop&kind=Deployment&workload=shop-worker
    &containers=app~1~2Gi~2~4Gi,proxy~100m~128Mi~~&revision=7c9d8f6b5d&request_uid=<uid>&operation=CREATE
Authorization: kube-res-foresight-AK <access key>:<access secret>
```

| Parameter | Meaning |
|---|---|
| `namespace`, `kind`, `workload` | which module is asked about |
| `containers` | the containers of the Pod, as above |
| `revision` | `pod-template-hash` or `controller-revision-hash`; one admission record is kept per revision |
| `request_uid` | the AdmissionReview uid; a question without it is answered but not recorded |
| `operation` | the admission operation |

## Answers

The figures are in `data`. `module`, `version` and `valid_until` are left out of the examples after the first.

A configured module; the Pod has two containers and the module names `app`:

```json
{"code": 10000, "msg": "success", "data": {
  "managed": true, "apply": true, "reason": "applied V20261201-018, on the node pool compute",
  "module": "shop-worker", "version": 19, "valid_until": "2026-12-01T15:10:20Z",
  "container": "app",
  "resources": {"cpu_milli": 1400, "memory_bytes": 2550136832}, "limits": {},
  "node_pool": "compute", "node_selector": {"pool": "compute"}
}}
```

The policy then writes this to the Pod; `proxy` is not touched, and the limits stay as declared because the module manages none:

```yaml
spec:
  nodeSelector: {pool: compute}
  containers:
    - name: app
      resources:
        requests: {cpu: 1400m, memory: "2550136832"}
        limits: {cpu: "2", memory: 4Gi}
    - name: proxy
      resources:
        requests: {cpu: 100m, memory: 128Mi}
```

Answers that change nothing (HTTP 200 unless said otherwise):

| Case | `data` |
|---|---|
| no module for the workload | `{"managed": false, "apply": false, "reason": "no module manages this workload"}` |
| module only shows recommendations | `{"managed": true, "apply": false, "reason": "module \"shop-web\" is in recommend mode, not admission"}` |
| the named container is not in the Pod | `{"managed": true, "apply": false, "reason": "the Pod has no container \"app\", which the module names"}` |
| several containers, none named | `{"managed": true, "apply": false, "reason": "the Pod has 2 containers and the module names none: name the container on the module"}` |
| admission switched off | `{"managed": true, "apply": false, "reason": "admission mode is switched off by an administrator (forecast.allow_admission_mode)"}` |
| credential not bound to the cluster | HTTP 403 `{"code": 10001, "msg": "the credential is not bound to this cluster: ..."}` |
| no credential | HTTP 401 `{"code": 50108, "msg": "Authorization header is required"}` |

When the platform is unreachable or answers with an error, the policy uses `apply: false` and the Pod is created as declared.

## Verify in a cluster

```bash
kubectl get clusterpolicy kube-res-foresight-resources          # READY True
# a workload with a module in admission mode: roll it and read what the new Pod got
kubectl -n shop rollout restart deployment shop-worker
kubectl -n shop get pod -l app=shop-worker -o jsonpath='{.items[0].spec.containers[*].resources}{"\n"}{.items[0].spec.nodeSelector}{"\n"}'
# a workload without a module: the same command shows exactly what its template declares
```

Then open "Recommendations and execution > Admission records" on the platform: the roll has one record with the request uid, what was
declared and what was applied. A Pod added by scaling the same revision adds none.

Check these cases too: a Pod with a sidecar (only the named container changes), a ReplicaSet created by hand (not matched), a declared
limit below the recommended request on a module that manages no limit (the request is left as declared and the record says why).
