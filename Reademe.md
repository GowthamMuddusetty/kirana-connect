# Connect To Database
    mysql -h 127.0.0.1 -P 3306 -u root -p grocery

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