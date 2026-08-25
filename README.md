# failed-apply


sample validating webhook

```
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingWebhookConfiguration
metadata:
  name: "failedcm"
webhooks:
- name: "failedcm.example.com"
  namespaceSelector:
    matchExpressions:
    - key: kubernetes.io/metadata.name
      operator: In
      values:
      - kube-system
  rules:
  - apiGroups:   [""]
    apiVersions: ["v1"]
    operations:  ["*"]
    resources:   ["configmaps"]
    scope:       "Namespaced"
  clientConfig:
    service:
      namespace: "kube-system"
      name: "example-service"
    caBundle: ""
  admissionReviewVersions: ["v1"]
  sideEffects: None
  timeoutSeconds: 5
```