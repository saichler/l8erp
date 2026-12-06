/*
© 2025 Sharon Aicler (saichler@gmail.com)
Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
*/

// Vendor Portal Service Configuration
// Maps vendor sections to SCM (area 50) and FIN (area 40) service endpoints
(function() {
    'use strict';

    var VNDR = window.VNDR = window.VNDR || {};

    VNDR.sections = {
        'orders': {
            label: 'Orders', icon: '📦',
            services: [
                { key: 'purchaseorders', label: 'Purchase Orders', icon: '🛒', endpoint: '/50/PurchOrder', model: 'ScmPurchaseOrder', readOnly: true },
                { key: 'receiving', label: 'Receiving Orders', icon: '📥', endpoint: '/50/RecvOrder', model: 'ScmReceivingOrder', readOnly: true },
                { key: 'rfqs', label: 'RFQs', icon: '📝', endpoint: '/50/RFQ', model: 'ScmRequestForQuotation' },
                { key: 'blanketorders', label: 'Blanket Orders', icon: '📚', endpoint: '/50/BlnktOrder', model: 'ScmBlanketOrder', readOnly: true }
            ]
        },
        'invoices': {
            label: 'Invoices', icon: '💳',
            services: [
                { key: 'invoices', label: 'Purchase Invoices', icon: '📄', endpoint: '/40/PurchInv', model: 'PurchaseInvoice', readOnly: true },
                { key: 'payments', label: 'Payments', icon: '💰', endpoint: '/40/VndrPmt', model: 'VendorPayment', readOnly: true },
                { key: 'statements', label: 'Statements', icon: '🧾', endpoint: '/40/VndrStmt', model: 'VendorStatement', readOnly: true }
            ]
        },
        'collaboration': {
            label: 'Collaboration', icon: '🤝',
            services: [
                { key: 'collaboration', label: 'Supplier Collaboration', icon: '🤝', endpoint: '/50/SupCollab', model: 'ScmSupplierCollaboration' },
                { key: 'scorecards', label: 'Scorecards', icon: '⭐', endpoint: '/50/SupplrCard', model: 'ScmSupplierScorecard', readOnly: true }
            ]
        },
        'returns': {
            label: 'Returns', icon: '↩️',
            services: [
                { key: 'returnauths', label: 'Return Authorizations', icon: '↩️', endpoint: '/50/ReturnAuth', model: 'ScmReturnAuthorization', readOnly: true }
            ]
        }
    };

    // Build a flat service lookup: model -> service
    VNDR.serviceMap = {};
    Object.values(VNDR.sections).forEach(function(section) {
        section.services.forEach(function(svc) {
            VNDR.serviceMap[svc.model] = svc;
        });
    });
})();
