import { z } from 'zod';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AppLayout from '@/layouts/AppLayout';
import type { Item } from '@/types';

interface Props {
    item?: Item;
}

const itemSchema = z.object({
    name: z.string().trim().min(1, 'Enter a name.').max(255),
    sku: z.string().trim().min(1, 'Enter a sku.').max(255),
    price: z.number({ error: 'Enter a number.' }),
    stock: z.number({ error: 'Enter a number.' }),
    active: z.boolean(),
});

export default function Form({ item }: Props) {
    const form = useAppForm({
        defaultValues: {
            name: item?.name ?? '',
            sku: item?.sku ?? '',
            price: item?.price ?? (null as number | null),
            stock: item?.stock ?? (null as number | null),
            active: item?.active ?? false,
        },
        validators: { onSubmit: itemSchema },
        onSubmit: ({ formApi }) =>
            item ? submit(formApi, 'put', `/items/${item.id}`) : submit(formApi, 'post', '/items'),
    });

    return (
        <Card className="max-w-2xl">
            <CardHeader>
                <CardTitle>{item ? 'Edit item' : 'New item'}</CardTitle>
                <CardDescription>{item ? 'Change the item and save it.' : 'Fill in the new item.'}</CardDescription>
            </CardHeader>
            <CardContent>
                <form.AppForm>
                    <form.Form>
                        <FieldGroup>
                            <form.AppField name="name">{(field) => <field.TextField label="Name" />}</form.AppField>
                            <form.AppField name="sku">{(field) => <field.TextField label="Sku" />}</form.AppField>
                            <form.AppField name="price">{(field) => <field.NumberField label="Price" />}</form.AppField>
                            <form.AppField name="stock">{(field) => <field.NumberField label="Stock" />}</form.AppField>
                            <form.AppField name="active">
                                {(field) => <field.CheckboxField label="Active" />}
                            </form.AppField>
                            <div>
                                <form.SubmitButton>{item ? 'Save item' : 'Create item'}</form.SubmitButton>
                            </div>
                        </FieldGroup>
                    </form.Form>
                </form.AppForm>
            </CardContent>
        </Card>
    );
}

Form.layout = [AppLayout, { title: 'Item', breadcrumbs: [{ title: 'Items', href: '/items' }] }];
