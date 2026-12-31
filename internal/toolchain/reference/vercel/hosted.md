# Vercel operations in Crake

Guided init reviews a new project's team and Production deployment before creating resources. It uses the bundled CLI session to create the scoped project, submits Production to the returned project ID, and checks for readiness and a verified alias on the exact recorded deployment. When the app has a Supabase connection, Vercel receives the public app settings and Crake verifies the deployed smoke route. [Deployment CLI help](deploy.txt) · [Authenticated CLI API help](api.txt)

Use the selected team and project IDs for project inspection and deployment. For Crake's Preview workflow, verify an existing ready Production deployment before uploading a Preview candidate. Vercel can assign the first deployment of a project to Production. [Deployment environments](https://vercel.com/docs/deployments/environments) · [Deploy command](https://vercel.com/docs/cli/deploy)

Crake submits the Preview with an attempt identifier in deployment metadata. When a submission response is lost, reconcile the recorded attempt against deployments of the same team and project. Verify the resulting deployment target, readiness and smoke endpoint before returning success. [List deployments](https://vercel.com/docs/rest-api/deployments/list-deployments) · [Get a deployment](https://vercel.com/docs/rest-api/deployments/get-a-deployment-by-id-or-url)
