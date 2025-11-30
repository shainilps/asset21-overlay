# Asset21 Overlay Service Example

This example demonstrates how to integrate and manage Asset21 tokens as topics within the overlay services engine using a MongoDB backend. Each distinct Asset21 token `symbol` is treated as a separate topic.

## Features

-   **Dynamic Topic Registration:** Shows how to configure multiple Asset21 token types and dynamically register a dedicated `Asset21TopicManager` for each `symbol` as a unique topic.
-   **Asset21 Parsing and Validation:** Leverages the core `engine`'s Asset21 parsing and validation logic.
-   **Engine Initialization:** Provides an example of initializing the overlay `Engine` with a **MongoDB-backed storage** and a mock chain tracker.

## How to Run

### 1. Start MongoDB using Docker

First, ensure you have Docker installed and running.

```bash
# Pull the MongoDB Docker image
docker pull mongo:latest

# Run a MongoDB container (named asset21-mongodb)
docker run --name asset21-mongodb -p 27017:27017 -d --rm mongo:latest
```
You can verify the container is running with `docker ps`.

### 2. Navigate to the example directory

```bash
cd examples/asset21-overlay
```

### 3. Run the example application

```bash
go run main.go
```
The application will attempt to connect to the MongoDB container at `mongodb://localhost:27017`. You can override this by setting the `MONGO_URI` environment variable.

## Expected Output

You will see log messages indicating:
-   The start and end of the example.
-   Successful connection to MongoDB.
-   The registration of the `Asset21TopicManager` for the `T2056` symbol (and any other symbols you configure).
-   A list of all registered topic managers with their metadata.
-   Conceptual messages about dummy transaction submission. The submission will likely print an error because it uses dummy BEEF data and a mock `ChainTracker` (which cannot perform SPV verification or transaction lookups). However, if the `InsertOutput` call is reached, you will see a log from the MongoDB storage about inserting the output.

## Configuration

The `main.go` file contains a hardcoded `asset21Tokens` map. You can modify this map to define additional Asset21 token symbols and their specific configurations (approver public key, protocol, operation, symbol, token ID).

```go
	asset21Tokens := map[string]Asset21Config{
		"T2056": {
			ApproverPubKeyHex: "034ddd5b89fd8b87ff1152a353dbe7ae79ab0320de63c1228d9558af00e115107e",
			ExpectedProtocol:  "asset-21",
			ExpectedOperation: "transfer",
			ExpectedSymbol:    "T2056",
			ExpectedTokenID:   "8668cb38ec83847b7d04694aac32b126dfdc450416a3e3c8e5c7f271e2092a9c_0",
		},
		// Add more asset21 symbols here as needed
	}
```

## Further Development

This example uses a mock implementation for `chaintracker.ChainTracker`.
For a production environment or a more complete demonstration, you would replace this with a concrete implementation that connects to a live blockchain chain tracker to perform SPV verification and transaction lookups.
