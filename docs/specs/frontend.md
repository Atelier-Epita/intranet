# Frontend guidelines

You should follow the following simple frontend guidelines

- Do not bloat the frontend
- Do not use rounded boxes everywhere
- Every page should be fully translated between french and english (french being the main language for the frontend)
- Loading should be asyncronious, you should not have to wait on all ressources to display the page
- Put text equivalent for every images
- Use pagination
- Admin accounts should be able to be used as user accounts, a bit like gitlab admin mode, some features should need a toggle
    this does not apply to features located in different menus, for example the administratives should not have to trigger the admin mode to see financial demands or the financial status
    you should hide the button the user does not have the permission to use

    admin mode: should show ressources the users has no resons to have access in normal time like projects that does not belong to him
    but for exemple user managment does not go in that categorie as it should be in a different menu

## Image management

Follow best practicies for image managment, we expect low to medium traffic to the website and as sush preloading pages or images might be an option to make the experience more seemless
but you should also avoid loading thousands of images to show a single page

Images should directly come from the S3 buckets for images and be done using secure presign urls
This goes for most data stored on s3

Image should eitheir be sent as webp or svg

## Search bar
There are two types of search bar

- Main search bar
often located at the top, should be able to search thru every kind of ressources the user has access to and this with non exact match a bit like a google search bar
this will create a menu directly under the search bar showing the matches


- Narrowed search bar
For exemple if i have a list of tools and i want to filter for them
this should not create a menu as it is directly integrated to the menu under it
and should instead sort the menu under it

Both search bar should not need "enter" to start searching instead it should as the user is typing but keeping in mind server performance and usage (maybe adding a delai?)

## Frontend style

- Visual identity of the association [HERE](./style/visual_identity.md)

## Inputs
You should use the correct style of inputs especially for security and if it seems usefull hide the fields behind a spoiler box

You should automatically interpret most input files and convert them if needed (for exemple images)

## Lower bar
The lower bar should contains standard legal informations
