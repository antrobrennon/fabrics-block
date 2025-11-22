const { Contract } = require('fabric-contract-api');

class CredentialContract extends Contract {
    
    constructor() {
        super('CredentialContract');
    }

    // === INITIALIZE LEDGER ===
    async initLedger(ctx) {
        console.info('============= START : Initialize Ledger ===========');
        const credentials = [
            {
                credentialId: 'CRED001',
                userId: 'USER001',
                userName: 'John Doe',
                documentHash: 'QmXyz123IpFsHaSh001',
                issuer: 'Org1MSP',  // Using test network MSP
                credentialType: 'Bachelor Degree',
                issueDate: '2024-01-15',
                status: 'APPROVED',
                ipfsUrl: 'https://ipfs.io/ipfs/QmXyz123IpFsHaSh001'
            }
        ];

        for (const credential of credentials) {
            await ctx.stub.putState(credential.credentialId, Buffer.from(JSON.stringify(credential)));
            console.info(`Added credential: ${credential.credentialId}`);
        }
        console.info('============= END : Initialize Ledger ===========');
    }

    // === ISSUE CREDENTIAL (Any organization can issue in test) ===
    async issueCredential(ctx, credentialId, userId, userName, documentHash, credentialType) {
        console.info(`============= START : Issue Credential ${credentialId} ===========`);
        
        const clientMSP = ctx.clientIdentity.getMSPID();
        
        const credential = {
            docType: 'credential',
            credentialId: credentialId,
            userId: userId,
            userName: userName,
            documentHash: documentHash,
            issuer: clientMSP,  // Use actual MSP from caller
            credentialType: credentialType,
            issueDate: new Date().toISOString(),
            status: 'ISSUED',
            ipfsUrl: `https://ipfs.io/ipfs/${documentHash}`
        };

        await ctx.stub.putState(credentialId, Buffer.from(JSON.stringify(credential)));
        
        console.info(`============= END : Issue Credential ${credentialId} ===========`);
        return JSON.stringify(credential);
    }

    // === VERIFY CREDENTIAL (Anyone can verify) ===
    async verifyCredential(ctx, credentialId) {
        console.info(`============= START : Verify Credential ${credentialId} ===========`);
        
        const credentialJSON = await ctx.stub.getState(credentialId);
        if (!credentialJSON || credentialJSON.length === 0) {
            throw new Error(`Credential ${credentialId} does not exist`);
        }

        const credential = JSON.parse(credentialJSON.toString());
        
        // Return verification result
        const verificationResult = {
            exists: true,
            credentialId: credential.credentialId,
            userId: credential.userId,
            userName: credential.userName,
            issuer: credential.issuer,
            status: credential.status,
            issueDate: credential.issueDate,
            isValid: credential.status === 'APPROVED' || credential.status === 'ISSUED',
            ipfsUrl: credential.ipfsUrl
        };

        console.info(`============= END : Verify Credential ${credentialId} ===========`);
        return JSON.stringify(verificationResult);
    }

    // === GET CREDENTIAL BY ID ===
    async getCredential(ctx, credentialId) {
        const credentialJSON = await ctx.stub.getState(credentialId);
        if (!credentialJSON || credentialJSON.length === 0) {
            throw new Error(`Credential ${credentialId} does not exist`);
        }
        return credentialJSON.toString();
    }

    // === GET ALL CREDENTIALS FOR A USER ===
    async getUserCredentials(ctx, userId) {
        const queryString = {
            selector: {
                docType: 'credential',
                userId: userId
            }
        };
        
        return await this.queryWithQueryString(ctx, JSON.stringify(queryString));
    }

    // === GET ALL CREDENTIALS ===
    async getAllCredentials(ctx) {
        const allResults = [];
        const iterator = await ctx.stub.getStateByRange('', '');
        let result = await iterator.next();
        
        while (!result.done) {
            const strValue = Buffer.from(result.value.value.toString()).toString('utf8');
            try {
                const record = JSON.parse(strValue);
                if (record.docType === 'credential') {
                    allResults.push(record);
                }
            } catch (err) {
                console.log(err);
            }
            result = await iterator.next();
        }
        return JSON.stringify(allResults);
    }

    // === HELPER: QUERY WITH COUCHDB ===
    async queryWithQueryString(ctx, queryString) {
        console.log(`Query: ${queryString}`);
        
        const resultsIterator = await ctx.stub.getQueryResult(queryString);
        const allResults = [];

        while (true) {
            const res = await resultsIterator.next();
            if (res.value && res.value.value.toString()) {
                const strValue = Buffer.from(res.value.value.toString()).toString('utf8');
                try {
                    const record = JSON.parse(strValue);
                    allResults.push(record);
                } catch (err) {
                    console.log(err);
                }
            }
            if (res.done) {
                await resultsIterator.close();
                return JSON.stringify(allResults);
            }
        }
    }

    // === HEALTH CHECK ===
    async ping(ctx) {
        return 'Credential Management System is operational!';
    }
}

module.exports = CredentialContract;
