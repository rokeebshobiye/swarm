resource "kubernetes_namespace_v1" "agent_platform" {
  metadata {
    name = var.namespace
  }
}

resource "kubernetes_config_map_v1" "config" {
  metadata {
    name      = "agent-platform-config"
    namespace = kubernetes_namespace_v1.agent_platform.metadata[0].name
  }

  data = {
    PORT                 = ":8080"
    STORE_DRIVER         = "postgres"
    QUEUE_DRIVER         = "redis"
    MEMORY_DRIVER        = "postgres"
    RUN_EMBEDDED_WORKER  = "false"
    LLM_PROVIDER         = var.llm_provider
    GITHUB_CLIENT        = var.github_client
    WORKSPACE_ROOT       = "/workspaces"
    DASHBOARD_ROOT       = "/app/apps/dashboard"
    GITHUB_API_BASE_URL  = "https://api.github.com"
    OPENAI_BASE_URL      = "https://api.openai.com/v1"
    ANTHROPIC_BASE_URL   = "https://api.anthropic.com/v1"
    GEMINI_BASE_URL      = "https://generativelanguage.googleapis.com/v1beta"
  }
}

resource "kubernetes_secret_v1" "secrets" {
  metadata {
    name      = "agent-platform-secrets"
    namespace = kubernetes_namespace_v1.agent_platform.metadata[0].name
  }

  type = "Opaque"

  data = {
    DATABASE_URL               = var.database_url
    REDIS_URL                  = var.redis_url
    POSTGRES_DB                = var.postgres_db
    POSTGRES_USER              = var.postgres_user
    POSTGRES_PASSWORD          = var.postgres_password
    API_ADMIN_TOKENS           = var.api_admin_tokens
    API_OPERATOR_TOKENS        = var.api_operator_tokens
    API_VIEWER_TOKENS          = var.api_viewer_tokens
    OPENAI_API_KEY             = var.openai_api_key
    ANTHROPIC_API_KEY          = var.anthropic_api_key
    GEMINI_API_KEY             = var.gemini_api_key
    GITHUB_APP_ID              = var.github_app_id
    GITHUB_APP_INSTALLATION_ID = var.github_app_installation_id
    GITHUB_APP_PRIVATE_KEY     = var.github_app_private_key
    GITHUB_WEBHOOK_SECRET      = var.github_webhook_secret
  }
}

resource "kubernetes_service_v1" "postgres" {
  metadata {
    name      = "postgres"
    namespace = kubernetes_namespace_v1.agent_platform.metadata[0].name
    labels = {
      "app.kubernetes.io/name"      = "postgres"
      "app.kubernetes.io/component" = "database"
    }
  }

  spec {
    cluster_ip = "None"
    selector = {
      "app.kubernetes.io/name"      = "postgres"
      "app.kubernetes.io/component" = "database"
    }
    port {
      name        = "postgres"
      port        = 5432
      target_port = "postgres"
    }
  }
}

resource "kubernetes_stateful_set_v1" "postgres" {
  metadata {
    name      = "postgres"
    namespace = kubernetes_namespace_v1.agent_platform.metadata[0].name
    labels = {
      "app.kubernetes.io/name"      = "postgres"
      "app.kubernetes.io/component" = "database"
    }
  }

  spec {
    service_name = kubernetes_service_v1.postgres.metadata[0].name
    replicas     = 1

    selector {
      match_labels = {
        "app.kubernetes.io/name"      = "postgres"
        "app.kubernetes.io/component" = "database"
      }
    }

    template {
      metadata {
        labels = {
          "app.kubernetes.io/name"      = "postgres"
          "app.kubernetes.io/component" = "database"
        }
      }

      spec {
        container {
          name  = "postgres"
          image = "pgvector/pgvector:pg16"

          port {
            name           = "postgres"
            container_port = 5432
          }

          env {
            name = "POSTGRES_DB"
            value_from {
              secret_key_ref {
                name = kubernetes_secret_v1.secrets.metadata[0].name
                key  = "POSTGRES_DB"
              }
            }
          }

          env {
            name = "POSTGRES_USER"
            value_from {
              secret_key_ref {
                name = kubernetes_secret_v1.secrets.metadata[0].name
                key  = "POSTGRES_USER"
              }
            }
          }

          env {
            name = "POSTGRES_PASSWORD"
            value_from {
              secret_key_ref {
                name = kubernetes_secret_v1.secrets.metadata[0].name
                key  = "POSTGRES_PASSWORD"
              }
            }
          }

          readiness_probe {
            exec {
              command = ["pg_isready", "-U", "agent_platform"]
            }
            initial_delay_seconds = 5
            period_seconds        = 10
          }

          liveness_probe {
            exec {
              command = ["pg_isready", "-U", "agent_platform"]
            }
            initial_delay_seconds = 20
            period_seconds        = 20
          }

          resources {
            requests = {
              cpu    = "250m"
              memory = "512Mi"
            }
            limits = {
              cpu    = "1"
              memory = "1Gi"
            }
          }

          volume_mount {
            name       = "postgres-data"
            mount_path = "/var/lib/postgresql/data"
          }

        }
      }
    }

    volume_claim_template {
      metadata {
        name = "postgres-data"
      }

      spec {
        access_modes = ["ReadWriteOnce"]
        resources {
          requests = {
            storage = var.postgres_storage_size
          }
        }
      }
    }
  }
}

resource "kubernetes_job_v1" "migrate" {
  metadata {
    name      = "agent-platform-migrate"
    namespace = kubernetes_namespace_v1.agent_platform.metadata[0].name
    labels = {
      "app.kubernetes.io/name"      = "agent-platform"
      "app.kubernetes.io/component" = "database-migration"
    }
  }

  spec {
    backoff_limit = 6

    template {
      metadata {
        labels = {
          "app.kubernetes.io/name"      = "agent-platform"
          "app.kubernetes.io/component" = "database-migration"
        }
      }

      spec {
        restart_policy                  = "OnFailure"
        automount_service_account_token = false

        container {
          name    = "migrate"
          image   = var.api_image
          command = ["migrate"]

          env_from {
            secret_ref {
              name = kubernetes_secret_v1.secrets.metadata[0].name
            }
          }
        }
      }
    }
  }

  wait_for_completion = true
  depends_on          = [kubernetes_stateful_set_v1.postgres]
}

resource "kubernetes_deployment_v1" "redis" {
  metadata {
    name      = "redis"
    namespace = kubernetes_namespace_v1.agent_platform.metadata[0].name
    labels = {
      "app.kubernetes.io/name"      = "redis"
      "app.kubernetes.io/component" = "queue"
    }
  }

  spec {
    replicas = 1
    selector {
      match_labels = {
        "app.kubernetes.io/name"      = "redis"
        "app.kubernetes.io/component" = "queue"
      }
    }

    template {
      metadata {
        labels = {
          "app.kubernetes.io/name"      = "redis"
          "app.kubernetes.io/component" = "queue"
        }
      }

      spec {
        container {
          name  = "redis"
          image = "redis:7-alpine"

          port {
            name           = "redis"
            container_port = 6379
          }
        }
      }
    }
  }
}

resource "kubernetes_service_v1" "redis" {
  metadata {
    name      = "redis"
    namespace = kubernetes_namespace_v1.agent_platform.metadata[0].name
  }

  spec {
    selector = {
      "app.kubernetes.io/name"      = "redis"
      "app.kubernetes.io/component" = "queue"
    }
    port {
      name        = "redis"
      port        = 6379
      target_port = "redis"
    }
  }
}

resource "kubernetes_deployment_v1" "api" {
  metadata {
    name      = "agent-platform-api"
    namespace = kubernetes_namespace_v1.agent_platform.metadata[0].name
    labels = {
      "app.kubernetes.io/name"      = "agent-platform"
      "app.kubernetes.io/component" = "api"
    }
  }

  spec {
    replicas = var.api_replicas
    selector {
      match_labels = {
        "app.kubernetes.io/name"      = "agent-platform"
        "app.kubernetes.io/component" = "api"
      }
    }

    template {
      metadata {
        labels = {
          "app.kubernetes.io/name"      = "agent-platform"
          "app.kubernetes.io/component" = "api"
        }
      }

      spec {
        container {
          name              = "api"
          image             = var.api_image
          image_pull_policy = "IfNotPresent"

          port {
            name           = "http"
            container_port = 8080
          }

          env_from {
            config_map_ref {
              name = kubernetes_config_map_v1.config.metadata[0].name
            }
          }

          env_from {
            secret_ref {
              name = kubernetes_secret_v1.secrets.metadata[0].name
            }
          }

          readiness_probe {
            http_get {
              path = "/healthz"
              port = "http"
            }
            initial_delay_seconds = 5
            period_seconds        = 10
          }

          liveness_probe {
            http_get {
              path = "/healthz"
              port = "http"
            }
            initial_delay_seconds = 15
            period_seconds        = 20
          }

          volume_mount {
            name       = "workspaces"
            mount_path = "/workspaces"
          }
        }

        volume {
          name = "workspaces"
          empty_dir {}
        }
      }
    }
  }

  depends_on = [kubernetes_job_v1.migrate]
}

resource "kubernetes_service_v1" "api" {
  metadata {
    name      = "agent-platform-api"
    namespace = kubernetes_namespace_v1.agent_platform.metadata[0].name
  }

  spec {
    selector = {
      "app.kubernetes.io/name"      = "agent-platform"
      "app.kubernetes.io/component" = "api"
    }
    port {
      name        = "http"
      port        = 80
      target_port = "http"
    }
  }
}

resource "kubernetes_deployment_v1" "worker" {
  metadata {
    name      = "agent-platform-worker"
    namespace = kubernetes_namespace_v1.agent_platform.metadata[0].name
    labels = {
      "app.kubernetes.io/name"      = "agent-platform"
      "app.kubernetes.io/component" = "worker"
    }
  }

  spec {
    replicas = var.worker_replicas
    selector {
      match_labels = {
        "app.kubernetes.io/name"      = "agent-platform"
        "app.kubernetes.io/component" = "worker"
      }
    }

    template {
      metadata {
        labels = {
          "app.kubernetes.io/name"      = "agent-platform"
          "app.kubernetes.io/component" = "worker"
        }
      }

      spec {
        container {
          name              = "worker"
          image             = var.worker_image
          image_pull_policy = "IfNotPresent"

          env_from {
            config_map_ref {
              name = kubernetes_config_map_v1.config.metadata[0].name
            }
          }

          env_from {
            secret_ref {
              name = kubernetes_secret_v1.secrets.metadata[0].name
            }
          }

          volume_mount {
            name       = "workspaces"
            mount_path = "/workspaces"
          }
        }

        volume {
          name = "workspaces"
          empty_dir {}
        }
      }
    }
  }

  depends_on = [kubernetes_job_v1.migrate]
}
