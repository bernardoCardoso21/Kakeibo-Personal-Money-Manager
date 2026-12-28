# Install Kakeibo on your computer

This guide is for anyone. You don't need to know how to program, and you won't have to write any code.

Kakeibo runs entirely on your own computer. Your data stays there, and nobody else can open the app over the internet or your home network.

**Time needed:** most of it is waiting for downloads. The first start is the slowest, because your computer builds the app.

- [1. What you need](#1-what-you-need)
- [2. Install Docker Desktop](#2-install-docker-desktop)
- [3. Get your copy of Kakeibo](#3-get-your-copy-of-kakeibo)
- [4. Start Kakeibo](#4-start-kakeibo)
- [5. Your first steps in the app](#5-your-first-steps-in-the-app)
- [6. Everyday use](#6-everyday-use)
- [7. Update to a newer version](#7-update-to-a-newer-version)
- [8. Backups](#8-backups)
- [9. If something goes wrong](#9-if-something-goes-wrong)
- [10. Uninstall](#10-uninstall)

## 1. What you need

- A computer with Windows 10 or 11, macOS or Linux, where you are allowed to install programs.
- An internet connection to install Kakeibo and each time you run **start**. Once it is running, it works offline.
- A free GitHub account, if you want your own copy ("fork") of the project. You can also install without one.

> The Windows steps have been tested. The Mac steps have not been tried on a real Mac yet.

## 2. Install Docker Desktop

Docker Desktop is a free program for personal use. It runs apps like Kakeibo in a closed box, so you don't have to install their parts one by one.

1. Open <https://www.docker.com/products/docker-desktop/> and download the version for your computer. On a Mac, choose **Apple Silicon** or **Intel**: the Apple menu → **About This Mac** tells you which one you have.
2. Open the downloaded file and follow the installer. Keep the options it suggests.
3. On Windows, it may ask to install or update **WSL**, a Windows component that Docker needs. Accept, and restart the computer if it asks.
4. Open **Docker Desktop** and accept the terms. You can skip signing in and the questions.

**You should see:** the Docker Desktop window saying that the engine is running.

## 3. Get your copy of Kakeibo

1. Open <https://github.com/bernardoCardoso21/Kakeibo-Personal-Money-Manager>.
2. To have your own copy, sign in to GitHub, click **Fork** at the top right, then **Create fork**. To skip this, go to the next step.
3. Click the green **Code** button, then **Download ZIP**.
4. Extract the ZIP. On Windows, right-click it and choose **Extract All**. On a Mac, double-click it.
5. Move the extracted folder somewhere you will keep it, such as **Documents**.

**You should see:** a folder that contains files named `start` and `stop`. On Windows, some folders contain another folder with the same name. Open it until you see those files.

## 4. Start Kakeibo

Make sure Docker Desktop is open first.

**Windows**

1. Double-click **start.cmd**. If Windows shows two files called **start**, choose the one whose **Type** is **Windows Command Script**. The same goes for **stop**.
2. If a blue window says "Windows protected your PC", click **More info**, then **Run anyway**. Windows shows this for scripts downloaded from the internet.

**Mac and Linux**

1. Open the **Terminal** app. It's a window where you type commands.
2. Type `bash` and a space. Don't press Enter yet.
3. Drag the file `start.sh` from the folder into the Terminal window, then press Enter.

**Then, on every system**

1. The first time, it asks for an email and a password. These are the ones you will sign in with. The email is only a name for your account and nothing is ever sent to it, but it has to look like one, such as `ana@example.com`, without accents. The password can't contain `'` or `\`.
2. Wait. The first start downloads and builds the app, which can take several minutes, and a lot of text goes by. That is normal.

**You should see:** the message "Kakeibo is running at http://localhost:8088", and your browser opening the sign-in page.

## 5. Your first steps in the app

1. Sign in with the email and password you chose.
2. Open **Sources** and click **Add source**. A source is a place where you keep money, such as a bank account or cash. Enter how much is in it now.
3. Open **Budgets**, type how much you want to spend this month, and click **Save budget**.
4. Press the **N** key on any page to add an expense.
5. Open **Dashboard**. **Safe to spend today** tells you how much you can spend today and stay within your budget.

## 6. Everyday use

- **Open it:** go to <http://localhost:8088>. Bookmark it. This works only on the computer where Kakeibo is installed.
- **If the page doesn't open:** open Docker Desktop and run **start** again.
- **Stop it:** run **stop** (on a Mac or Linux, `stop.sh`, in the same way as `start.sh`). Your data is kept.

Unless you stopped it, Kakeibo starts again by itself when Docker Desktop opens.

Two things to know:

- Days and months follow the time in Lisbon, Portugal, wherever you are.
- The app has no option to change your password yet.

## 7. Update to a newer version

Each new version goes in a new folder. Your data isn't stored in the folder, so it carries over.

1. If you have a fork, open it on GitHub and click **Sync fork**, then **Update branch**.
2. Download and extract the ZIP again, as in [step 3](#3-get-your-copy-of-kakeibo). Use a new folder.
3. Copy these from the old folder to the new one:
   - the file `.env.install`, which holds your settings
   - the folder `backups`
4. Run **start** in the new folder. It makes a backup, then updates the app.
5. When everything looks right, you can delete the old folder.

On a Mac, files that start with a dot are hidden. Press **Cmd + Shift + .** in Finder to show them. On Linux, press **Ctrl + H** in most file managers.

## 8. Backups

Every time you run **start**, Kakeibo saves a copy of your data in the `backups` folder and keeps the 20 most recent. Copy that folder to a USB drive or a cloud folder now and then. If your computer breaks, copies on that same computer are lost too.

### Go back to a backup

This replaces the data in the app with the data in the backup.

1. Run **start**. It backs up what you have now, in case you change your mind.
2. In the `backups` folder, find the backup you want. The name contains its date and time: `kakeibo-home-20270115-093000.dump` is from 15 January 2027 at 09:30.
3. Open a terminal in the Kakeibo folder. On Windows, open the folder, click the address bar, type `powershell` and press Enter. On a Mac, right-click the folder and choose **New Terminal at Folder**.
4. Run these commands one at a time. In the second one, use the name of your backup. If any of them shows an error, stop there and don't run the next one.

   ```sh
   docker compose -f docker-compose.install.yml stop web api
   docker compose -f docker-compose.install.yml cp backups/kakeibo-home-20270115-093000.dump postgres:/tmp/restore.dump
   docker compose -f docker-compose.install.yml exec -T postgres pg_restore --list /tmp/restore.dump
   docker compose -f docker-compose.install.yml exec -T postgres dropdb -U kakeibo --force kakeibo
   docker compose -f docker-compose.install.yml exec -T postgres createdb -U kakeibo kakeibo
   docker compose -f docker-compose.install.yml exec -T postgres pg_restore -U kakeibo -d kakeibo --no-owner --exit-on-error /tmp/restore.dump
   ```

   The third command only checks that the backup can be read. It should print a long list.

5. Run **start** again.

## 9. If something goes wrong

| What you see                                                   | What to do                                                                                                                          |
| -------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| "Docker Desktop is not installed"                              | Do [step 2](#2-install-docker-desktop). If you have just installed it, restart the computer                                         |
| "Docker is not running"                                        | Open Docker Desktop, wait until it says the engine is running, then run **start** again                                             |
| A message that mentions a port                                 | Another program is using port 8088. Close it, or restart the computer, then run **start** again                                     |
| "The settings file .env.install is missing"                    | Copy `.env.install` from your previous Kakeibo folder into this one. If you no longer have it, see [below](#if-you-lost-envinstall) |
| "The backup failed"                                            | Your data hasn't changed. Check that the disk isn't full, restart Docker Desktop, then run **start** again                          |
| The first start seems stuck                                    | Building can take several minutes. If nothing changes for 15 minutes, close the window and run **start** again                      |
| The start fails while downloading                              | Check your internet connection and run **start** again. It continues from where it stopped                                          |
| You forgot your password                                       | Open `.env.install` with a text editor such as Notepad. It's next to `OWNER_PASSWORD`                                               |
| You changed the password in `.env.install` and it doesn't work | The app reads it only the first time it starts. Use the original password                                                           |

`.env.install` contains your password. Don't share it or upload it anywhere.

Still stuck? Open an issue on the [project page](https://github.com/bernardoCardoso21/Kakeibo-Personal-Money-Manager/issues) with the text you see in the window. Remove your email from it first.

### If you lost `.env.install`

Your data is still there, and so are the email and password you chose. You only need a new settings file:

1. Open a text editor, such as Notepad, and paste these two lines:

   ```text
   OWNER_EMAIL='me@example.com'
   JWT_SECRET='replace-this-with-40-or-more-random-letters-and-numbers'
   ```

2. Replace the email with yours, and the text after `JWT_SECRET=` with at least 40 random letters and numbers. Keep the quotes. You don't need to remember them.
3. Save it in the Kakeibo folder with the name `.env.install`. In Notepad, choose **All files** under **Save as type**, so it doesn't add `.txt` to the name.
4. Run **start**, and sign in with your original email and password.

## 10. Uninstall

Open a terminal in the Kakeibo folder, as in [Go back to a backup](#go-back-to-a-backup).

To remove the app but **keep your data** for later:

```sh
docker compose -f docker-compose.install.yml down
```

Keep `.env.install` too. You need it to use that data again.

> **Warning:** the next command permanently deletes everything you entered in Kakeibo. Only the files in the `backups` folder will be left.

```sh
docker compose -f docker-compose.install.yml down -v
```

After that, you can delete the Kakeibo folder and uninstall Docker Desktop like any other program.
