# AKS Store Demo Service fixtures

These Services come from a live deployment of [AKS Store Demo](https://github.com/migtools/k8s-apps-deployer/pull/21) at merge commit `5f572d35d4cb`, on AKS v1.34.12 provisioned by `ocpctl-deploy` build 59. The app's validation Jobs read the catalog through the internal load balancer and verified order readback. The app and its temporary namespace were removed after export.

The manifests come from `crane export` v0.11.1 with `--include-gk Service`. Only `store-front` and `store-admin` were retained. The namespace was normalized, and live metadata, status, and allocated addresses and node ports were removed. The Azure annotation and Service configuration needed for transformation tests were retained.

`store-front` is the internal Azure LoadBalancer case. Its intended OpenShift output is a `ClusterIP` Service with the same selector and port mapping, without the Azure annotation or LoadBalancer-only settings. `store-admin` is the unrelated `ClusterIP` control. A private Route, if needed, requires separate target configuration.

On Crane v0.11.1, the default pipeline (`KubernetesPlugin` followed by `xKStoOCPPlugin`) rendered `store-front` as `ClusterIP` and left `store-admin` unchanged. The full seven-Service export yielded the same result for `store-front`, including removal of the allocated node port; the other six Services were unchanged in the xKS stage. Setting `azure-internal-load-balancer` to `preserve` left both fixtures unchanged in the xKS stage. These checks verified local manifests. No application was deployed to OpenShift.
