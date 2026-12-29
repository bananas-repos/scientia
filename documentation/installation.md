# Check the requirements

Make sure to meet those requirement to avoid any bugs.

# Unpack

Unpack the release to a temporary folder.

# SQL

Create a database or use an existing one (a table prefix will be used) and write down the credentials.

## MySQL vs MariaDB

Scientia has been testet on both. But there is a change needed. The default is MySQL (no change needed there).

If you use MariaDB, you nee to change the following:

`utf8mb4_0900_ai_ci` replace it with `utf8mb4_unicode_520_ci` in:

+ scientia.sql.txt
+ add.php
+ edit.php
+ index.php
+ read.php

# Config

Copy `config.php.default` to `config.php` and open it.
Input your SQL credentials and update the other settings there.


# Create DB table

Open `scientia.sql.txt` file. Replace `#REPLACE_ME#` with your `DB_PREFIX` setting in your `config.php`. 
Run the given SQL command in the database you are using.
This command creates the needed tables. A Database will not be created.

# Upload

Upload the contents of the webroot from your temp folder onto your webserver.
Make sure the path matches the setting from the config.

# Directory permissions

Make sure the `log` directory has write permission to the webserver user.
