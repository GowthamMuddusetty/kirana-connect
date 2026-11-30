# Connect To Database
🔹 Option 1: Using MySQL Client (Installed Locally)

    mysql -h 127.0.0.1 -P 3306 -u root -p {DB_NAME}
    
🔹 Option 2: Accessing MySQL from Inside the Container

    # Step 1: Open a bash shell inside the MySQL container
    docker exec -it mysql /bin/bash

    # Step 2: Connect to the MySQL server from inside the container
    mysql -h 127.0.0.1 -P 3306 -u bhavs -p {DB_NAME}
                    or
    mysql -u bhavs -p

Password:

    {DB_PASSWORD}

# 🚀 Running MySQL with Docker Compose
The application requires a MySQL database. A docker-compose.yml file is already provided.
    
    docker-compose up -d 

# 🛠️ Building and Running Kirana Connect Application
    docker build -t kirana-connect .
    docker run -d --name kirana-connect --network="host" kirana-connect

# Query to gsql

    query{
        groceryList{
            id,
            itemName,
            quantity,
            category,
            addedDate
        }
    }

    query {
        groceryById(id: "24d38d4f-355d-4607-9248-763f4b0776e0") {
            id
            itemName
            quantity
            category
            addedDate
        }
    }

    mutation{
        addGrocery(input: {
            item_name: "Cheese",
            quantity: 3,
            category: "Dairy"
        }) {
            id
            itemName
            quantity
            category
            addedDate
        }
    }

## Generate JWT Secret

Run the following commands in PowerShell:

```powershell
$bytes = New-Object byte[] 32
[System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
[Convert]::ToBase64String($bytes)
```

Copy the generated secret into JWT_SECRET in the .env file.