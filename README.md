# crane-plugin-xks-to-ocp

A [Crane](https://github.com/migtools/crane) transform plugin for migrations
from managed Kubernetes services to OpenShift.

By default the plugin converts supported AKS internal LoadBalancer Services to
in-cluster Services. Use the stage option to preserve the source configuration.

## Build

Requires Go 1.24 or later.

```sh
make build
```

This creates `./crane-plugin-xks-to-ocp`. The generated binary is ignored by Git.
The `crane-plugin-` prefix allows Crane to discover the binary in its plugin
directory.

## Run

The plugin uses JSON on stdin and stdout. Crane invokes it once per resource.

Request plugin metadata:

```sh
echo '{}' | ./crane-plugin-xks-to-ocp
```

Submit a resource:

```sh
echo '{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"example"}}' | ./crane-plugin-xks-to-ocp
```

The transform response is `{}`, which tells Crane to keep the resource unchanged.

To use it with Crane, place the binary in a plugin directory. From a directory
with a Crane `export/` directory, list the plugins and run the xKS stage after
the built-in Kubernetes stage:

```sh
crane transform list-plugins --plugin-dir /path/to/plugins
crane transform KubernetesPlugin xKStoOCPPlugin --plugin-dir /path/to/plugins
```

Run the command with a fresh `transform/` directory. Crane uses the metadata
name `xKStoOCPPlugin` to select the stage. The `Plugin` suffix is required for
Crane to create a plugin stage. Tested with Crane v0.11.1.

## AKS internal LoadBalancer Services

By default this rule converts core `v1` Services with `spec.type: LoadBalancer`
and the exact annotation
`service.beta.kubernetes.io/azure-load-balancer-internal: "true"`.

To keep the source Service configuration in the xKS stage, set the option to
`preserve`:

```sh
crane transform KubernetesPlugin xKStoOCPPlugin --plugin-dir /path/to/plugins \
  --stage-optionals 'xKStoOCPPlugin={"azure-internal-load-balancer":"preserve"}'
```

Omit the option or set it to `cluster-ip` to use the default conversion. The
conversion keeps the Service selector and port mapping. It changes the type to
`ClusterIP` and removes the Azure annotation, LoadBalancer-only fields, external
traffic policy, and allocated node ports. The source export still records the
original exposure. Services with other Azure Service annotations or explicit
external IPs are left unchanged and need review. The rule applies to every
matching Service in the export.

Clients outside the cluster need a separately configured private endpoint, such
as a Route on a verified private router. The plugin does not create one. See
the [AKS Store Demo fixtures](testdata/aks-store-demo/README.md) for a live source
example and the expected changes.

## Development

- `main.go` connects the plugin to the Crane CLI protocol handler.
- `xks-to-ocp/plugin.go` defines plugin metadata and dispatches transform requests.
- `xks-to-ocp/aks/` contains AKS-specific transformations, their options, and tests.
- `go.mod` and `go.sum` pin dependencies.

Run the Go checks with `make test`.

See the [Crane transform plugin guide](https://github.com/migtools/crane-plugins/blob/main/docs/creating-crane-transform-plugin.md)
for the protocol and examples of future transforms.
