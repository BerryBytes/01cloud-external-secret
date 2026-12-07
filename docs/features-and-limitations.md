## 1. Highlighted Feature

The External secret module offers features to fetch and access the secret from external secret provider like AWS, GCP and HashiCorp Vault and integrate it into 01cloud applications.

### 1.1 Adding External Secrets to 01cloud

Easily include important data from AWS Secret Manager, GCP, and Vault in our 01cloud application.

### 1.2 Sync Data When We Want

We can choose when to sync external secret data and use it whenever we need it.

### 1.3 Keeping Secrets Fresh

We can update secret information and get data from another secret source whenever we need to by making necessary updates.

## 2. Limitations

Here are some constraints or restrictions we've identified.

### 2.1 Key Requirement in Template Environment
* In a template environment, it's essential to ensure that all keys specified in the `values.schema` must exist within the associated secret manager. Failure to meet this requirement may result in operational issues.

### 2.2 Enabled During Environment Creation
* The external secret feature can only be enabled during the initial environment setup. Once the environment is created, enabling this feature becomes restricted.

## 3. Bugs

*No known bugs as of currently*

## 4. Enhancement

Here are some proposed improvements for the external secret service.

### 4.1 Enabling External Secrets After Environment Creation

#### 4.1.1 Background
Once we've created a custom environment, we can turn on external secrets without having to make complex changes to the code. We're confident that this enhancement can work smoothly within the current setup of 01cloud.

#### 4.1.2 How We'll Do It
Since we know we can enable external secrets after setting up the environment without needing to make big changes to the code or how things work, let's talk about how we'll make it happen.

#### 4.1.3 What's Next
Here are the steps we'll take:
1. Find the specific parts of the code that deal with external secrets in both the user interface (UI) and the backend.
2. Set up triggers that will activate external secrets after the environment is created.
3. Make sure that the way we currently create and update external secrets stays the same.

By following these steps, we can smoothly add this enhancement to 01cloud.





