# Asset21 Overlay Service Example

This example demonstrates how to integrate and manage Asset21 tokens as topics within the overlay services engine.
Each distinct Asset21 token `symbol` is treated as a separate topic.

## Features

-   **Dynamic Topic Registration:** Shows how to configure multiple Asset21 token types and dynamically register a dedicated `Asset21TopicManager` for each `symbol` as a unique topic.
-   **Asset21 Parsing and Validation:** Leverages the core `engine`'s Asset21 parsing and validation logic.
-   **Engine Initialization:** Provides an example of initializing the overlay `Engine` with custom storage and chain tracker mocks.

## How to Run

1.  **Navigate to the example directory:**
    ```bash
    cd examples/asset21-overlay
    ```

2.  **Run the example application:**
    ```bash
    go run main.go
    ```

## Expected Output

You will see log messages indicating:
-   The start and end of the example.
-   The registration of the `Asset21TopicManager` for the `T2056` symbol (and any other symbols you configure).
-   A list of all registered topic managers with their metadata.
-   Conceptual messages about dummy transaction submission, which will fail as expected due to the use of mock storage and chain tracker and dummy BEEF data.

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

This example uses mock implementations for `engine.Storage` and `chaintracker.ChainTracker`.
For a production environment, you would replace these with concrete implementations that connect to your actual storage layer (e.g., a database) and a live blockchain chain tracker.
