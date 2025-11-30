# 🌐 Asset21 Overlay Service Project

This project implements an **Asset21 Overlay Service**, enabling the recognition, validation, and management of **Asset21 tokens** on the Bitcoin SV blockchain. It provides a foundational framework built upon `go-overlay-services` with integrated MongoDB persistence.

<br/>

## 🧠 How the Asset21 Overlay Service Works

This project extends the core concepts of Bitcoin SV Overlay Services to specifically handle **Asset21 tokens**. At its heart, it leverages an `engine.Engine` to process blockchain transactions, treating each unique Asset21 token `symbol` as a distinct "topic".

**Key Concepts:**

-   **Asset21 Tokens:** These are custom tokens defined by a specific inscription format within Bitcoin SV transactions. Our service parses and validates these inscriptions.
-   **Topics:** In the context of the overlay engine, a "topic" represents a distinct asset type. Here, each unique Asset21 token symbol (e.g., "T2056", "MYTOKEN") is registered as its own topic. This allows the system to manage multiple Asset21 token types concurrently.
-   **Topic Managers (`engine.TopicManager`):** For each registered Asset21 token topic, a dedicated `Asset21TopicManager` instance is responsible for:
    *   **Identifying Admissible Outputs:** Parsing transaction outputs to detect valid Asset21 inscriptions and extracting their details.
    *   **Validating Asset21 Rules:** Ensuring that the detected Asset21 tokens conform to their defined protocol (e.g., correct inscription format, valid locking script).
-   **MongoDB Persistence (`engine.Storage`):** The service uses MongoDB to persistently store and retrieve the state of Asset21 UTXOs (Unspent Transaction Outputs) for each topic. This includes the token's inscription data and its associated metadata.
-   **Transaction Processing:** When a transaction (in BEEF format) is submitted to the engine, it undergoes:
    1.  **Parsing & Validation:** The `Asset21TopicManager` checks the transaction's outputs for valid Asset21 inscriptions.
    2.  **State Update:** Validated Asset21 UTXOs are recorded in MongoDB, and any spent Asset21 inputs are updated.

By focusing on Asset21, this project demonstrates a concrete application of overlay services for custom token management.

<br/>

## ✨ Features

-   **Native Asset21 Token Support:** Full recognition, parsing, and validation of Asset21 token inscriptions.
-   **Dynamic Token Topic Management:** Each unique Asset21 token symbol is managed as a distinct topic, allowing for flexible support of multiple token types.
-   **MongoDB Persistence:** Robust storage and retrieval of Asset21 UTXOs and their metadata using a MongoDB backend.
-   **Extensible Overlay Engine:** Built upon the `go-overlay-services` core, allowing for further extension with other overlay protocols.

<br/>

## 📦 Installation & Setup

This project requires **Go (v1.24+)** and **Docker** for running MongoDB.

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/bsv-blockchain/go-overlay-services.git # Assuming this is still the repo name
    cd go-overlay-services # Or whatever your project directory is now named
    ```

2.  **Start MongoDB using Docker:**
    Ensure Docker is installed and running. This command will pull the MongoDB image and start a container named `asset21-mongodb` accessible on `localhost:27017`.

    ```bash
    docker pull mongo:latest
    docker run --name asset21-mongodb -p 27017:27017 -d --rm mongo:latest
    ```
    Verify the container is running with `docker ps`.

3.  **Install Go Dependencies:**
    From the project root:
    ```bash
    go mod tidy
    go mod download
    ```

<br/>

## ▶️ How to Run the Asset21 Overlay Service

Once the setup is complete, you can run the Asset21 service:

```bash
go run main.go
```

**Expected Output:**

You will see log messages indicating:
-   The service startup and successful connection to MongoDB.
-   Dynamic registration of Asset21 token topics (e.g., "T2056").
-   A conceptual transaction submission. This submission is performed with dummy BEEF data and a mocked blockchain `ChainTracker`, so it will likely fail during SPV verification. However, the MongoDB persistence logic for handling Asset21 UTXOs is active.

<br/>

## ⚙️ Configuration

The `main.go` file contains a hardcoded `asset21Tokens` map where you can define the Asset21 token symbols you wish to manage.

```go
	asset21Tokens := map[string]Asset21Config{
		"T2056": {
			ApproverPubKeyHex: "034ddd5b89fd8b87ff1152a353dbe7ae79ab0320de63c1228d9558af00e115107e",
			ExpectedProtocol:  "asset-21",
			ExpectedOperation: "transfer",
			ExpectedSymbol:    "T2056",
			ExpectedTokenID:   "8668cb38ec83847b7d04694aac32b126dfdc450416a3e3c8e5c7f271e2092a9c_0",
		},
		// Add more asset21 symbols here (e.g., for different genesis or operations)
		// "MYTOKEN": {
		// 	ApproverPubKeyHex: "...",
		// 	ExpectedProtocol:  "asset-21",
		// 	ExpectedOperation: "mint",
		// 	ExpectedSymbol:    "MYTOKEN",
		// 	ExpectedTokenID:   "...",
		// },
	}
```

<br/>

## 📚 Further Development

This project provides a strong foundation for Asset21 token management. Areas for further development include:

-   **Real `ChainTracker` Integration:** Replacing the mocked `ChainTracker` with a connection to a live Bitcoin SV node or service to enable full SPV verification and blockchain interaction.
-   **API Endpoints:** Implementing HTTP API endpoints to submit Asset21 transactions or query Asset21 UTXO states.
-   **Advanced Asset21 Operations:** Expanding `Asset21TopicManager` to support more complex Asset21 operations (e.g., minting, burning, freezing) beyond basic transfers.
-   **User Interface:** Developing a user interface for easier interaction with the Asset21 overlay service.

<br/>

## 🤝 Contributing & Support

Contributions are welcome! Please refer to the original `go-overlay-services` project's guidelines for contributing if you intend to integrate these changes back.

<br/>

## 📝 License

This project is licensed under the OpenBSV License (as per the original `go-overlay-services` project).