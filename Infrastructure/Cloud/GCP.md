# GCP

To learn:
- Different processer series (C4, C4A, N4, C3, C3D, T2A, T2D, ...)
- A software engineer should always **have sense** about sizes & capacities.

The Cloud shell has one code editor as well.

A good source: https://www.in28minutes.com/gcp-bookshelf

## Regional vs Zonal

In regional architecture, resources are automatically distributed and **replicated** across **multiple Availability Zones** (typically 3) within a single region (e.g., `us-central1`).

We know basics like how are availability and cost in both of these architectures.

| Criterion | Zonal Architecture | Regional Architecture |
| :--- | :--- | :--- |
| **Network Latency** | **Lower.** Data traffic stays strictly within the same physical data center, minimizing inter-service latency. | **Slightly Higher.** Synchronous data replication and inter-pod traffic across zones introduce slight network latency. |
| **Use Cases** | Development/Testing environments, non-critical workloads, batch processing, latency-sensitive single-node apps. | Production environments, mission-critical applications, enterprise databases requiring high uptime SLAs. |

Well, the Regional mode obviously seems a better option, when we have **sensitive data** or a **payment service** or when **downtime is very bad for us**. But in what cases we use Zonal mode? Some of them are listed here:
* **Ephemeral Staging & Dev Environments:**
  * **Scenario:** A feature branch environment spun up by a CI/CD pipeline for PR testing.
  * **Why Zonal:** If zone `us-central1-a` experiences an outage, developers can re-deploy to another zone or wait out the downtime. High availability is unnecessary, and running multi-zone nodes for short-lived testing wastes budget.

* **Batch Processing & Data Crunching (Stateless / Re-runnable):**
  * **Scenario:** Overnight video transcoding jobs, machine learning model training (e.g., PyTorch on GPUs), or daily financial report generation.
  * **Why Zonal:** The workloads can be restarted from checkpoints if a zone fails. Placing GPU/TPU worker nodes in a single zone avoids cross-zone latency and avoids high data-transfer egress costs during massive network reads.

* **Low-Latency In-Memory Caching (Single-Node Redis / Memcached):**
  * **Scenario:** A transient session-store or L1 cache where microsecond response times are critical and data loss is tolerable because it can be rebuilt from the primary DB.
  * **Why Zonal:** Eliminates the ~1–2ms network latency added by cross-zone synchronous replication.

## Google Kubenetes Engine (GKE)

A cluster of k8s is **on only 1 region**. Not just in GKE, but also in EKS (Amazon). The interaction between control plane and worker nodes should be really fast, which is not possible over more than one region.

- What is release channel?

Seems like managing kubernetes has 5 items:
- Setting up infra, servers, etc. 
- Installung k8s
- Setting up control plane and worker nodes
- Configuring worker nodes (Type, scaling)
- Workloads

The first 3 items are always handled by GCP. The GKE has two modes:
* Standard mode: Customer can manage only the last **two items**
* Autopilot mode: Customr can manage only the last **item**

In Workload tab you see all Kubernetes resources which run pods.

### Differences between Autopilot and Standard mode

The key cost factor: In standard, you pay for the whole node, but in autopilot, you pay just for CPU/memory requests. 

In Autopilot, Scaling up takes a lot of time. 

#### Why standard?

Having full-access is usefull for some bunch of scenarios:
- Installing custom agents on nodes. Where SSH access to nodes is needed.
- Using Spot VMs
- Running Hybrid clusters 

Idk what are the things mentiond above, read them later.

### Cloud shell

For interacting with clusters, we get the credentials for the cluster from `gcloud` command, then inside that cluster we run for example `kubectl expose ...`.

We can **simply copy** the "get credential" command from the clusters pannel in GKE.

### Autoscaling worker nodes

There is a `gcloud` command for it. The command may change later, but the idea will sure stay. The commands are `gcloud resize` and `gcloud update ... --enable-autoscaling ...`.

The command does some configuration for the **node-pool**. 

### Cluster types

- Zonal cluster: Only the conrol plane is in one region. But worker nodes can be spreaded in multiple regions. 
- Regional Cluster: Both worker and master nodes are spreaded across multipl regions. **In GKE autopilot clusters are always regional**. 
- Private Cluster: All the communication between clusters happen in a private network.
- Confidential GKE node pool
- Alpha Cluster: NOT for production. 

## Multi-region Architecture

Instead of stretching a single cluster across regions, production architectures deploy **multiple independent clusters** (one per region) and unify them via higher-level management and networking layers:

* **Multi-Cluster Architecture (Isolated Regional Clusters):**
Deploy separate Kubernetes clusters in each target region (e.g., `us-central1` and `europe-west1`) and federate them using cloud-native or open-source control planes:
  * **GKE Fleets & Multi-Cluster Ingress (MCI):** Groups regional GKE clusters into a single logical Fleet. MCI provisions a Global Anycast IP that automatically routes user traffic to the nearest healthy regional cluster based on latency and availability.
  * **Cross-Cluster Service Mesh:** Tools such as **Istio**, **Cilium Cluster Mesh**, or **Submariner** bridge pod networks across regional boundaries, enabling direct service-to-service discovery and encrypted traffic between clusters.


* **Synchronized Multi-Cluster Deployment (GitOps):**
Continuous delivery engines like **ArgoCD** (using ApplicationSets) or **Flux** monitor a single source-of-truth Git repository and concurrently reconcile identical application manifests across all regional clusters.

## Scenarios and Solutions

### Keeping you costs low
Use Autopilot. 
If you are using Standard, use SpotVMs and **Comitted use discounts**. Choose right machine type. 

### Best practices

- Shielded GKE
- K8s releases and cluster upgrades: It is a managed upgrade experience with multiple channels (rapid, regular, stable). With it we can make sure that k8s is up to dated with it's latest version. 
- Confidential GKE Nodes
- GKE sandbox: For undtrusted workloads.

## Machine Configuration

There are different machine families:
- General Purpose
- Compute Optimized
- Memory Optimized
- Storage Optimized
- GPU
- TPU

For each of above there is a list. For example for "General Purpose" family we have these configurations:

| Series | Description | vCPUs |
| :--- | :--- | :--- |
| C4 | Consistently high performance | 2 - 288 |
| C4A | Arm-based consistently high performance | 1 - 72 |
| C4D | Consistently high performance | 2 - 384 |
| N4 | Flexible & cost-optimized | 2 - 80 |
| N4A | Arm-based flexibility & cost optimization | 1 - 64 |
| N4D | Flexible & cost-optimized | 2 - 96 |
| C3 | Consistently high performance | 4 - 192 |
| C3D | Consistently high performance | 4 - 360 |
| E2 | Low cost, day-to-day computing | 0.25 - 32 |
| N2 | Balanced price & performance | 2 - 128 |
| N2D | Balanced price & performance | 2 - 224 |
| T2A | Scale-out workloads | 1 - 48 |
| T2D | Scale-out workloads | 1 - 60 |
| N1 | Balanced price & performance | 0.5 - 96 |

And for each of them we have different **machine types**, in which you can configure Cores and Memory.

## Zones

## KMS
**K**ey **M**anagement **S**ervice. 

We can at first create a **key ring**, and then inside that keyring, we create a **key**. This key is used to encrypt and decrypt the data.

When creating VM instances, disks, etc, we can use this key usually in **Advanced Configuration** section.

Google encrypts all disks by default, but retains control of the keys. Creating and assigning your own key in Cloud KMS (Customer-Managed Encryption Key) grants three specific capabilities:

* **Access Control & Immediate Revocation (Kill Switch):** Disabling or destroying the key in KMS immediately prevents Google from decrypting the disk data, stopping the VM and rendering the data permanently unreadable.
* **Automated Key Rotation:** You can enforce organizational compliance policies by configuring the key to rotate automatically on a set schedule (e.g., every 30 or 90 days).
* **Granular Audit Logs:** Cloud KMS logs record exactly which service or user accessed the key to read or write disk data, along with the exact timestamp.

For deleting a key, if you just delete a key and don't disable it's rotation period, the key would get re-created after that period. 

### Encryption

Before talking about Databases and Storages, we need to understand encryption. 

Data can have these states:
- Data in rest: When it is simply in a Database, backup, archive, anything.
- Data in motion: When data is being transferred
  - In and out of Cloud: Security is much more important here than "Within Cloud".
  - within Cloud
- Data in use: e.g. the data in RAM

## Storage

### Block Storage

Our hard disks (Which are attached to our computers) are block storages.

New names:
- Direct-attached storage (DAS)
- Storage Area Network (SAN): High speed network. Used by high performance databases.

Block Storages on GCP:
- Persistent Disks:
  - Network storages. They can be presented on a different host
  - More durable
  - Very flexible. The size can change in use. 
  - Regional PDs are 2x more expensive than regional zones.
  - They can be attached to or detached from a VM
  - Usecase: run your own Database
  - They support snapshots (unlike Local SSDs)
- Local SSDs:
  - Physically attached to an instance --> lifecycle tied to a VM instance --> It's temporary
  - Lower latencies
  - Only few machine types support it (e.g. E2 doesn't)
  - SCSI and NVMe interfaces
  - Larger SSDS require move vCPUs

We can attach these disks while creating a new VM instance.
### File Storage

For example a video-editting application.

File Storages on GCP: 
- Filestore

## Networking

## Designing

Break the problem down to 5 layers:
- Networking & Perimeter Security
- Encryption
- Compute Layer
- Database Layer
- Storage

### Reources

#### Official Google Cloud Resources

* **Google Cloud Architecture Center (`[cloud.google.com/architecture](https://cloud.google.com/architecture)`, `https://docs.cloud.google.com/docs`):** Primary hub containing hundreds of reference architectures categorized by industry and domain (Networking, GKE, Security), complete with diagrams, service trade-offs, and Terraform code.
* **Enterprise Foundations Blueprint & Application Deployment:** Step-by-step security blueprints within the Architecture Center showing how to integrate VPCs, Cloud KMS, Cloud Armor, and GKE.
* **Google Cloud YouTube Channel (Architecture & Engineering Playlists):** Short whiteboard/slide walkthroughs by Google engineers breaking down real-world scaling and system design scenarios.

#### Interview & Practice Resources

* **`donnemartin/system-design-primer` (GitHub):** The standard framework for structuring system design interview answers across Compute, Network, Storage, Security, and trade-offs.
* **ByteByteGo & `diagrams.net` (draw.io):** ByteByteGo provides clear architectural breakdowns, while `diagrams.net` includes official GCP icon sets and pre-built GCP cloud templates.
* **GCP Professional Cloud Architect Case Studies:** Official Google exam scenarios (**Mountkirk Games**, **TerramEarth**, **EHR Healthcare**, and **Helicopter Racing League**)—reviewing their solutions teaches exact interview-style architectural reasoning.

**Quick Start:** Search for `GKE multi-regional architecture` or `Three-tier web app` in the Google Cloud Architecture Center to study interview-grade diagrams and rationales.

### GCP Network toolbox

- Core Infrastructure & Routing
  - VPC: Virtual Private Cloud. Unlike other cloud platforms, it is global and can be in multiple regions. But subnets are only in one region. 
- Load Balancing & Content Delivery
- Network Security & Perimeter
- DNS
- Hybrid & Multi-Cloud Connectivity
- Network Observability & Diagnostics