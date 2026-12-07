The JFrog Artifactory plugin can be used with HashiCorp Packer to identify, retrieve, and upload artifacts. It provides three data sources and three post-processors.

The data sources locate artifacts, download supporting files, and optionally download and import OVA, OVF, or VMTX images into vCenter as templates. Image files are checked and converted when necessary before import.

The post-processors upload image files, upload supporting files, and update artifact properties.

NOTE: The `artifactory-import` component makes use of the VMware OVFTool. This must be installed on the machine where the plugin will be executed from to function properly.


### Installation

To install this plugin, copy and paste this code into your Packer configuration, then run [`packer init`](https://www.packer.io/docs/commands/init).

```hcl
packer {
  required_plugins {
    artifactory = {
      source  = "github.com/rptcloud/artifactory"
      version = ">=1.0.27"
    }
  }
}
```

Alternatively, you can use `packer plugins install` to manage installation of this plugin.

```sh
$ packer plugins install github.com/rptcloud/artifactory
```

### Components
The following components are available with the Artifactory plugin.

#### Data Sources
- [artifactory](https://github.com/rptcloud/packer-plugin-artifactory/blob/main/docs/datasources/datasource.mdx) - Filter and locate target artifacts and retrieve information necessary to work with them.

- [artifactory-import](https://github.com/rptcloud/packer-plugin-artifactory/blob/main/docs/datasources/artifact_import.mdx) - Optionally download image artifacts (OVA, OVF, or VMTX) and/or import into vCenter as a template (for use with vsphere-clone builder plugin).

- [artifactory-download-other](https://github.com/rptcloud/packer-plugin-artifactory/blob/main/docs/datasources/download_other.mdx) - Download non-image artifacts that may support the image itself, such as script files, metadata, etc.

#### Post-Processors
- [artifactory-upload](https://github.com/rptcloud/packer-plugin-artifactory/blob/main/docs/post-processors/artifact_upload.mdx) - Upload newly built image artifacts (OVA, OVF, or VMTX) to JFrog Artifactory.

- [artifactory-update-props](https://github.com/rptcloud/packer-plugin-artifactory/blob/main/docs/post-processors/update_props.mdx) - Update the properties of an existing or newly created image artifact stored in Jfrog Artifactory.

- [artifactory-upload-other](https://github.com/rptcloud/packer-plugin-artifactory/blob/main/docs/post-processors/upload_other.mdx) - Upload non-image artifacts that may support the image itself, such as script files, metadata, etc.

### Authentication
There are several ways to provide credentials for JFrog Artifactory authentication, which uses a bearer token when making each underlying request. The following authentication methods are supported:

- Static credentials
- Variables file
- Environment variables
    - Exported
    - .env File
- HashiCorp Vault

#### Server API Address
When you create a repository, JFrog shows its URL. That URL points at the repository itself and ends in `/api/generic/<repository>` (for a generic repository):

![Repository URL shown after creating a generic repository](https://raw.githubusercontent.com/rptcloud/packer-plugin-artifactory/main/docs/img/artifactory-repo-url.png)

The plugin needs the **server API address**: the same URL cut off right after `/api`. The repository is given separately, in each component's path settings (for example `artifactory_path` or `target_path`).

| | Example |
|---|---|
| Repository URL from JFrog | `https://<instance>.jfrog.io/artifactory/api/generic/<repository>` |
| **Server API address for the plugin** | `https://<instance>.jfrog.io/artifactory/api` |
| Self-hosted equivalent | `https://server.domain.com:8081/artifactory/api` |

#### Identity Token
1. In the JFrog Platform, open the user menu in the upper-right corner and select **Edit Profile**.
2. Enter your password and click **Unlock**.
3. Click **Generate an Identity Token**, give it a description, and copy the token.

![Generating an identity token from Edit Profile](https://raw.githubusercontent.com/rptcloud/packer-plugin-artifactory/main/docs/img/artifactory-identity-token.png)

JFrog shows the token only once, so store it somewhere safe, such as your password manager. The token has the same access as your account. Provide it through an environment variable or a variables file rather than writing it into a template (see below).

#### Static Credentials
Static credentials, though not recommended, can be provided using the server API address and identity token as follows:

```hcl
data "artifactory" "basic-example" {
  artifactory_server = "https://server.domain.com:8081/artifactory/api"
  artifactory_token  = "1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p7q8r9s0t"
}

data "artifactory-import" "basic-example" {
  artifactory_server = "https://server.domain.com:8081/artifactory/api"
  artifactory_token  = "1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p7q8r9s0t"

  vcenter_server     = "vc01.domain.com"
  vcenter_user       = "auser@domain.com"
  vcenter_password   = "MyP@$$w0rd!"
}
```
#### Variables File
Input variables values can be supplied through the use of either a `.pkrvars.hcl` or `.auto.pkrvars.hcl` file.

Ensure a corresponding input variable definition is present for each as shown below, and use the `var.` reference in the data source.

**Usage: Variables File**
Variable Definitions:
```
variable "artif_token" {
  type        = string
  description = "Identity token of the Artifactory account with access to execute commands"
  sensitive   = true
  default     = env("ARTIFACTORY_TOKEN")
}

variable "artif_server" {
  type        = string
  description = "The Artifactory API server address"
  default     = env("ARTIFACTORY_SERVER")
}

variable "vc_server" {
  type        = string
  description = "vCenter Server FQDN/IP address"
  default     = env("VCENTER_SERVER")
}

variable "vc_user" {
  type        = string
  description = "vCenter User account"
  default     = env("VCENTER_USER")
}

variable "vc_password" {
  type        = string
  description = "vCenter User account password"
  sensitive   = true
  default     = env("VCENTER_PASSWORD")
}
```
Set the Variables in a .auto.pkrvars.hcl File:
```
artif_server = "https://server.domain.com:8081/artifactory/api"
artif_token  = "1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p7q8r9s0t"
vc_server    = "vc01.domain.com"
vc_user      = "auser@domain.com"
vc_password  = "MyP@$$w0rd!"

```

#### Environment Variables
Credentials can be provided via the `ARTIFACTORY_SERVER` and `ARTIFACTORY_TOKEN` environment variables, which represent the target Artifactory server instance's API address and Artifactory identity token of the account with access to query artifacts and execute operations.

Ensure a corresponding input variable definition is present for each as shown below, and use the `var.` reference in the data source.

**Usage:  Exported**
Variable Definitions:
```
variable "artif_token" {
  type        = string
  description = "Identity token of the Artifactory account with access to execute commands"
  sensitive   = true
  default     = env("ARTIFACTORY_TOKEN")
}

variable "artif_server" {
  type        = string
  description = "The Artifactory API server address"
  default     = env("ARTIFACTORY_SERVER")
}

variable "vc_server" {
  type        = string
  description = "vCenter Server FQDN/IP address"
  default     = env("VCENTER_SERVER")
}

variable "vc_user" {
  type        = string
  description = "vCenter User account"
  default     = env("VCENTER_USER")
}

variable "vc_password" {
  type        = string
  description = "vCenter User account password"
  sensitive   = true
  default     = env("VCENTER_PASSWORD")
}
```
Set the Environment Variables:
```
export ARTIFACTORY_SERVER=https://server.domain.com:8081/artifactory/api
export ARTIFACTORY_TOKEN=1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p7q8r9s0t
export VCENTER_SERVER=vc01.domain.com
export VCENTER_USER=auser@domain.com
export VCENTER_PASSWORD='MyP@$$w0rd!'
```

By default, vCenter TLS certificates are verified. For legacy environments with self-signed certificates, set `VSPHERE_INSECURE_SKIP_TLS_VERIFY=true`; use this only when certificate verification cannot be configured.

**Usage:  .env**
If using a `.env` file, include it at the root of your configuration. Ensure an entry is added for it to your `.gitignore` file to prevent storing sensitive data in your repository.

Ensure a corresponding input variable definition is present for each as shown below, and use the `var.` reference in the data source.

Variable Definitions:
```
variable "artif_token" {
  type        = string
  description = "Identity token of the Artifactory account with access to execute commands"
  sensitive   = true
  default     = env("ARTIFACTORY_TOKEN")
}

variable "artif_server" {
  type        = string
  description = "The Artifactory API server address"
  default     = env("ARTIFACTORY_SERVER")
}

variable "vc_server" {
  type        = string
  description = "vCenter Server FQDN/IP address"
  default     = env("VCENTER_SERVER")
}

variable "vc_user" {
  type        = string
  description = "vCenter User account"
  default     = env("VCENTER_USER")
}

variable "vc_password" {
  type        = string
  description = "vCenter User account password"
  sensitive   = true
  default     = env("VCENTER_PASSWORD")
}
```
Set the Environment Variables in the .env File:
```
ARTIFACTORY_SERVER=https://server.domain.com:8081/artifactory/api
ARTIFACTORY_TOKEN=1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p7q8r9s0t
VCENTER_SERVER=vc01.domain.com
VCENTER_USER=auser@domain.com
VCENTER_PASSWORD=MyP@$$w0rd!
```

#### HashiCorp Vault
Credentials can be read from HashiCorp Vault at build time with Packer's built-in [`vault()`](https://developer.hashicorp.com/packer/docs/templates/hcl_templates/functions/contextual/vault) function, so they are never stored on the build machine. The function reads from the KV secrets engine (version 1 or 2).

Requirements:
- `vault()` can only be used in a `local`, not in a variable's default value. Reference the local from the data source or post-processor.
- Passing a local to a data source needs a recent version of Packer. Packer 1.11 evaluates data sources before locals and fails with `This object does not have an attribute named ...`; this was tested successfully with Packer 1.16.3.
- Packer connects to Vault using the standard `VAULT_ADDR` and `VAULT_TOKEN` environment variables (plus `VAULT_NAMESPACE` if you use namespaces, and `VAULT_CACERT` or `VAULT_SKIP_VERIFY` for self-signed certificates). The Vault token only needs read access to the secret's path.

**Usage: Vault**
Store the secret (KV version 2 mounted at `secret/`):
```sh
vault kv put secret/packer/artifactory token=-   # paste the identity token, then Ctrl+D
```

Read it in the template. For KV version 2, include `/data/` in the path:
```hcl
local "artif_token" {
  expression = vault("/secret/data/packer/artifactory", "token")
  sensitive  = true
}

data "artifactory" "basic-example" {
  artifactory_server = var.artif_server
  artifactory_token  = local.artif_token
}
```

The same approach works for the vCenter password, for example `vault("/secret/data/packer/vcenter", "password")`.

### Troubleshooting

**Detailed logs.** Set both of these before running `packer build`:
```
export LOGGING=DEBUG          # SDK log level: INFO (default), WARN, ERROR, or DEBUG
export PACKER_LOG=1           # have Packer write its log
export PACKER_LOG_PATH=packer_log.txt   # optional: write the log to a file
```
The plugin and the SDKs it uses write their log lines to stderr, which Packer copies into its log. These include each API request, the vCenter register status, and the template result.

**"Artifactory rejected the request".** Artifactory returned HTTP 401 or 403. Check that the token is valid and that its account can access the repository. This is reported separately from "not found", so a bad token is never mistaken for a missing artifact.

**"vCenter rejected the login" (in the log; the build itself reports that the import did not complete).** Check the vCenter user name and password. The login is only attempted over HTTPS. If vCenter uses a self-signed certificate, set `VSPHERE_INSECURE_SKIP_TLS_VERIFY=true`.
