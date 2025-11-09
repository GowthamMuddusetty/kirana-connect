# Connect To Database
🔹 Option 1: Using MySQL Client (Installed Locally)

If you already have the MySQL client installed on your host machine, run:

    mysql -h 127.0.0.1 -P 3306 -u root -p grocery
    
🔹 Option 2: Accessing MySQL from Inside the Container

If you prefer to enter the MySQL container and connect from there:

    # Step 1: Open a bash shell inside the MySQL container
    docker exec -it mysql /bin/bash

    # Step 2: Connect to the MySQL server from inside the container
    mysql -h 127.0.0.1 -P 3306 -u root -p grocery

Password:

    root

# 🚀 Running MySQL with Docker Compose
The application requires a MySQL database. A docker-compose.yml file is already provided.
    
    docker-compose up -d 

# 🛠️ Building and Running Grocery Application
    docker build -t grocery-app .
    docker run -d --name grocery-app --network="host" grocery-app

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